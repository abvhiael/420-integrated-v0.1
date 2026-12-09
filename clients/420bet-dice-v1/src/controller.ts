import type { DiceSessionJournal, PendingDiceWager } from './session.js';
import type { Address, Hex } from 'viem';
import {
  DiceV1Client420,
  DiceReceiptError,
  CANONICAL_DICE_VERSION,
  type DiceParams,
  type PlaceDiceWagerRequest,
  type PlacedDiceWager,
} from './client.js';

export type DicePlayerPhase =
  | 'disconnected'
  | 'validating-session'
  | 'ready'
  | 'submitting'
  | 'waiting-randomness'
  | 'result-ready'
  | 'settled'
  | 'error';

export type DiceBetDraft = DiceParams & {
  stake: bigint;
  maxGrossPayout: bigint;
};

export type SessionValidation = {
  authorized: boolean;
  expiresAt?: bigint;
  reason?: string;
};

export type SessionValidator = (input: {
  account: Address;
  gameVersionId: Hex;
  stake: bigint;
}) => Promise<SessionValidation>;

export type DicePlayerConfig = {
  operatorId: Hex;
  gameVersionId: Hex;
  correlationKey: () => Hex;
  deadlineSeconds: bigint;
};

export type DiceHistoryEntry = {
  wagerId: Hex;
  params: DiceParams;
  stake: bigint;
  maxGrossPayout: bigint;
  transactionHash: Hex;
};

export type DiceVerification = {
  verified: boolean;
  paramsMatch: boolean;
  randomnessFulfilled: boolean;
  settlementMatchesResult: boolean;
  wagerId: Hex;
  roll?: number;
  randomnessRoot?: Hex;
  outcome?: number;
  grossPayout?: bigint;
};

export type DicePlayerState = {
  phase: DicePlayerPhase;
  account?: Address;
  session?: SessionValidation;
  draft: DiceBetDraft;
  active?: DiceHistoryEntry;
  snapshot?: Awaited<ReturnType<DiceV1Client420['snapshot']>>;
  history: DiceHistoryEntry[];
  error?: string;
};

const DEFAULT_DRAFT: DiceBetDraft = {
  rollUnder: true,
  threshold: 5000,
  stake: 0n,
  maxGrossPayout: 0n,
  winGrossPayout: 0n,
};

function assertDraft(draft: DiceBetDraft, canonical: boolean): void {
  if (!Number.isInteger(draft.threshold) || draft.threshold <= 0 || draft.threshold >= 10_000) throw new Error('threshold must be between 1 and 9999');
  if (draft.stake <= 0n) throw new Error('stake must be positive');
  if (canonical) return;
  if (draft.winGrossPayout <= draft.stake) throw new Error('win gross payout must exceed stake');
  if (draft.maxGrossPayout < draft.winGrossPayout) throw new Error('max gross payout must cover win gross payout');
}

export function winChanceBps(draft: Pick<DiceBetDraft, 'rollUnder' | 'threshold'>): number {
  return draft.rollUnder ? draft.threshold : 10_000 - draft.threshold;
}

export class DicePlayerController420 {
  private stateValue: DicePlayerState = {
    phase: 'disconnected',
    draft: { ...DEFAULT_DRAFT },
    history: [],
  };

  private submitting = false;

  constructor(
    readonly client: DiceV1Client420,
    readonly config: DicePlayerConfig,
    readonly validateSession: SessionValidator,
    readonly journal?: DiceSessionJournal,
  ) {}

  get state(): Readonly<DicePlayerState> {
    return this.stateValue;
  }

  async connect(): Promise<Readonly<DicePlayerState>> {
    const account = this.client.walletClient.account.address;
    this.stateValue = { ...this.stateValue, phase: 'validating-session', account, error: undefined };
    await this.revalidateSession();
    if (this.journal) await this.resume();
    return this.stateValue;
  }

  disconnect(): void {
    this.stateValue = {
      phase: 'disconnected',
      draft: { ...DEFAULT_DRAFT },
      history: this.stateValue.history,
    };
  }

  setBetDraft(patch: Partial<DiceBetDraft>): Readonly<DicePlayerState> {
    if (this.stateValue.phase === 'submitting') throw new Error('cannot edit while submitting');
    this.stateValue = {
      ...this.stateValue,
      draft: { ...this.stateValue.draft, ...patch },
      error: undefined,
    };
    return this.stateValue;
  }

  async revalidateSession(): Promise<Readonly<DicePlayerState>> {
    const account = this.stateValue.account ?? this.client.walletClient.account.address;
    this.stateValue = { ...this.stateValue, phase: 'validating-session', account, error: undefined };
    const session = await this.validateSession({
      account,
      gameVersionId: this.config.gameVersionId,
      stake: this.stateValue.draft.stake,
    });
    this.stateValue = {
      ...this.stateValue,
      session,
      phase: session.authorized ? 'ready' : 'error',
      error: session.authorized ? undefined : session.reason ?? 'session is not authorized for DiceV1',
    };
    return this.stateValue;
  }

  get usesCanonicalPayout(): boolean {
    return this.config.gameVersionId === CANONICAL_DICE_VERSION;
  }

  get hasPendingSubmission(): boolean {
    return Boolean(this.journal?.read().pending);
  }

  async submit(): Promise<PlacedDiceWager> {
    if (this.submitting) throw new Error('A Dice submission is already in progress.');
    this.submitting = true;
    try {
      return await (this.journal ? this.journal.run(() => this.submitWager()) : this.submitWager());
    } catch (error) {
      this.stateValue = { ...this.stateValue, phase: 'error', error: error instanceof Error ? error.message : String(error) };
      throw error;
    } finally {
      this.submitting = false;
    }
  }

  private async submitWager(): Promise<PlacedDiceWager> {
    const { account, draft } = this.stateValue;
    if (!account) throw new Error('wallet not connected');
    if (this.hasPendingSubmission) throw new Error('Recover the pending Dice submission before placing another wager.');
    assertDraft(draft, this.usesCanonicalPayout);
    this.stateValue = { ...this.stateValue, phase: 'submitting', error: undefined };

    const session = await this.validateSession({ account, gameVersionId: this.config.gameVersionId, stake: draft.stake });
    this.stateValue = { ...this.stateValue, session };
    if (!session.authorized) throw new Error(session.reason ?? 'session is not authorized for Dice');

    const { rollUnder, threshold, stake, winGrossPayout, maxGrossPayout } = draft;
    const gross = this.usesCanonicalPayout ? await this.client.quoteGross(stake, rollUnder, threshold) : winGrossPayout;
    const params = { rollUnder, threshold, winGrossPayout: gross };
    const request = {
      operatorId: this.config.operatorId,
      gameVersionId: this.config.gameVersionId,
      stake, maxGrossPayout: this.usesCanonicalPayout ? gross : maxGrossPayout,
      correlationKey: this.config.correlationKey(),
      deadline: BigInt(Math.floor(Date.now() / 1000)) + this.config.deadlineSeconds,
      params,
    };
    const journal = this.journal;
    const stored = journal?.read() ?? {};
    let pending: PendingDiceWager | undefined;
    try {
      const placed = await this.client.placeWager(request, hash => {
        pending = { request, hash };
        journal?.write({ ...stored, pending });
      }, () => {
        pending = { request };
        journal?.write({ ...stored, pending });
      });
      journal?.write({ latest: { request, hash: placed.transactionHash, placed } });
      this.track(request, placed);
      return placed;
    } catch (error) {
      if (pending && ((!pending.hash && walletRejected(error)) || (error instanceof DiceReceiptError && error.terminal))) journal?.write(stored);
      throw error;
    }
  }

  private track(request: PlaceDiceWagerRequest, placed: PlacedDiceWager): void {
    const active = {
      wagerId: placed.wagerId,
      params: request.params,
      stake: request.stake,
      maxGrossPayout: request.maxGrossPayout,
      transactionHash: placed.transactionHash,
    };
    this.stateValue = {
      ...this.stateValue, phase: 'waiting-randomness', active, snapshot: undefined, error: undefined,
      history: [active, ...this.stateValue.history.filter(entry => entry.wagerId !== active.wagerId)],
    };
  }

  async resume(walletHash?: Hex): Promise<void> {
    const journal = this.journal;
    if (!journal) return;
    try {
      await journal.run(async () => {
        const { latest, pending } = journal.read();
        if (latest) this.track(latest.request, latest.placed);
        if (pending) {
          const hash = walletHash || pending.hash;
          if (!hash) throw new Error('Enter the transaction hash from your wallet to recover the pending submission.');
          try {
            const placed = await this.client.confirmWager(pending.request, hash);
            journal.write({ latest: { request: pending.request, hash: placed.transactionHash, placed } });
            this.track(pending.request, placed);
          } catch (error) {
            if (error instanceof DiceReceiptError && error.terminal && !walletHash) journal.write({ latest });
            throw error;
          }
        }
        if (this.stateValue.active) await this.refresh();
      });
    } catch (error) {
      this.stateValue = { ...this.stateValue, error: error instanceof Error ? error.message : String(error) };
    }
  }

  async refresh(wagerId = this.stateValue.active?.wagerId): Promise<Readonly<DicePlayerState>> {
    if (!wagerId) throw new Error('no active wager');
    const entry = this.stateValue.history.find((item) => item.wagerId === wagerId);
    if (!entry) throw new Error('wager is not tracked by this controller');

    const snapshot = await this.client.snapshot(wagerId, entry.params);
    if (!snapshot.paramsMatch || snapshot.wager.player.toLowerCase() !== this.client.walletClient.account.address.toLowerCase()
        || snapshot.wager.gameVersionId.toLowerCase() !== this.config.gameVersionId.toLowerCase()
        || snapshot.wager.stake !== entry.stake || snapshot.wager.maxGrossPayout !== entry.maxGrossPayout) {
      throw new Error('Saved Dice wager does not match the canonical account, version or terms.');
    }
    let phase: DicePlayerPhase = 'waiting-randomness';
    if (snapshot.resultAvailable) phase = 'result-ready';
    if (snapshot.settlementExists) phase = 'settled';

    this.stateValue = {
      ...this.stateValue,
      phase,
      active: entry,
      snapshot,
      error: undefined,
    };
    return this.stateValue;
  }

  async openHistory(wagerId: Hex): Promise<Readonly<DicePlayerState>> {
    return this.refresh(wagerId);
  }

  verifyRoll(): DiceVerification {
    const active = this.stateValue.active;
    const snapshot = this.stateValue.snapshot;
    if (!active || !snapshot) throw new Error('no loaded wager snapshot');

    const randomnessFulfilled = snapshot.randomnessRequested && snapshot.randomness.fulfilled;
    const settlementMatchesResult = !snapshot.settlementExists || (
      snapshot.resultAvailable
      && snapshot.settlement.outcome === snapshot.result.outcome
      && snapshot.settlement.grossPayout === snapshot.result.grossPayout
    );
    const verified = snapshot.paramsMatch
      && randomnessFulfilled
      && snapshot.resultAvailable
      && settlementMatchesResult;

    return {
      verified,
      paramsMatch: snapshot.paramsMatch,
      randomnessFulfilled,
      settlementMatchesResult,
      wagerId: active.wagerId,
      roll: snapshot.resultAvailable ? snapshot.result.roll : undefined,
      randomnessRoot: snapshot.resultAvailable ? snapshot.result.randomnessRoot : undefined,
      outcome: snapshot.resultAvailable ? snapshot.result.outcome : undefined,
      grossPayout: snapshot.resultAvailable ? snapshot.result.grossPayout : undefined,
    };
  }
}

function walletRejected(error: unknown): boolean {
  for (let current = error; current && typeof current === 'object'; current = (current as { cause?: unknown }).cause) {
    if ('code' in current && current.code === 4001) return true;
  }
  return false;
}
