import {
  type Account,
  type Address,
  type Chain,
  type Hex,
  type PublicClient,
  type Transport,
  type WalletClient,
  parseEventLogs,
  encodeFunctionData,
  keccak256,
  toBytes,
  zeroAddress,
} from 'viem';
import { canonicalDicePlacementAbi, diceAbi, diceViewAbi, wagerRouterAbi } from './abis.js';

export const CANONICAL_DICE_VERSION = keccak256(toBytes('420BET.GAME.DICE.V2'));

const erc20Abi = [
  {
    type: 'function',
    name: 'approve',
    stateMutability: 'nonpayable',
    inputs: [
      { name: 'spender', type: 'address' },
      { name: 'amount', type: 'uint256' },
    ],
    outputs: [{ name: '', type: 'bool' }],
  },
] as const;

export type DiceParams = {
  rollUnder: boolean;
  threshold: number;
  winGrossPayout: bigint;
};

export type DiceClientAddresses = {
  dice: Address;
  diceView: Address;
  wagerRouter: Address;
  vault: Address;
  asset: Address;
};

export type PlaceDiceWagerRequest = {
  operatorId: Hex;
  gameVersionId: Hex;
  stake: bigint;
  maxGrossPayout: bigint;
  correlationKey: Hex;
  deadline: bigint;
  params: DiceParams;
};

export type PlacedDiceWager = {
  transactionHash: Hex;
  wagerId: Hex;
  reservedLiability: bigint;
  paramsHash: Hex;
};

type ConnectedPublicClient = PublicClient<Transport, Chain>;
type ConnectedWalletClient = WalletClient<Transport, Chain, Account>;

export class DiceV1Client420 {
  constructor(
    readonly publicClient: ConnectedPublicClient,
    readonly walletClient: ConnectedWalletClient,
    readonly addresses: DiceClientAddresses,
    readonly assertWalletIdentity: () => Promise<void> = async () => {},
  ) {}

  async hashParams(params: DiceParams): Promise<Hex> {
    return this.publicClient.readContract({
      address: this.addresses.dice,
      abi: diceAbi,
      functionName: 'hashParams',
      args: [params],
    });
  }

  async snapshot(wagerId: Hex, params: DiceParams) {
    return this.publicClient.readContract({
      address: this.addresses.diceView,
      abi: diceViewAbi,
      functionName: 'snapshot',
      args: [wagerId, params],
    });
  }

  async approveStake(amount: bigint): Promise<Hex | null> {
    if (this.addresses.asset === zeroAddress) return null;

    await this.assertWalletIdentity();
    return this.walletClient.writeContract({
      address: this.addresses.asset,
      abi: erc20Abi,
      functionName: 'approve',
      args: [this.addresses.vault, amount],
    });
  }

  async quoteGross(stake: bigint, rollUnder: boolean, threshold: number): Promise<bigint> {
    return this.publicClient.readContract({
      address: this.addresses.dice, abi: diceAbi, functionName: 'quoteGross', args: [stake, rollUnder, threshold],
    });
  }

  private async placement(request: PlaceDiceWagerRequest) {
    const paramsHash = await this.hashParams(request.params);
    const args = {
      operatorId: request.operatorId,
      gameVersionId: request.gameVersionId,
      stake: request.stake,
      maxGrossPayout: request.maxGrossPayout,
      paramsHash,
      correlationKey: request.correlationKey,
      deadline: request.deadline,
    };
    const data = request.gameVersionId === CANONICAL_DICE_VERSION
      ? encodeFunctionData({ abi: canonicalDicePlacementAbi, functionName: 'placeDiceWager', args: [args, request.params] })
      : encodeFunctionData({ abi: wagerRouterAbi, functionName: 'placeWager', args: [args] });
    const value = this.addresses.asset === zeroAddress ? request.stake : 0n;
    return { data, value, paramsHash };
  }

  async placeWager(
    request: PlaceDiceWagerRequest,
    onBroadcast: (hash: Hex) => void = () => {},
    beforeBroadcast: () => void = () => {},
  ): Promise<PlacedDiceWager> {
    const { data, value } = await this.placement(request);
    await this.assertWalletIdentity();
    beforeBroadcast();
    const hash = await this.walletClient.sendTransaction({ to: this.addresses.wagerRouter, data, value });
    onBroadcast(hash);
    return this.confirmWager(request, hash, onBroadcast);
  }

  async confirmWager(
    request: PlaceDiceWagerRequest,
    hash: Hex,
    onReplacement: (hash: Hex) => void = () => {},
  ): Promise<PlacedDiceWager> {
    const { data, value, paramsHash } = await this.placement(request);
    const receipt = await this.publicClient.waitForTransactionReceipt({
      hash,
      timeout: 30_000,
      onReplaced: ({ reason, transaction }) => { if (reason === 'repriced') onReplacement(transaction.hash); },
    });
    const transaction = await this.publicClient.getTransaction({ hash: receipt.transactionHash });
    if (transaction.from.toLowerCase() !== this.walletClient.account.address.toLowerCase()
        || transaction.to?.toLowerCase() !== this.addresses.wagerRouter.toLowerCase()
        || transaction.input.toLowerCase() !== data.toLowerCase()
        || transaction.value !== value) {
      throw new DiceReceiptError('The transaction was replaced with a different action.', transaction.from.toLowerCase() === this.walletClient.account.address.toLowerCase() && receipt.transactionHash !== hash);
    }
    if (receipt.status !== 'success') throw new DiceReceiptError('The wager transaction reverted.', true);

    const events = parseEventLogs({
      abi: wagerRouterAbi,
      logs: receipt.logs,
      eventName: 'WagerAcceptanceCompleted',
      strict: true,
    });
    const accepted = events.filter(({ address, args }) =>
      address.toLowerCase() === this.addresses.wagerRouter.toLowerCase()
      && args.player.toLowerCase() === this.walletClient.account.address.toLowerCase()
      && args.gameVersionId.toLowerCase() === request.gameVersionId.toLowerCase()
      && args.stake === request.stake && args.maxGrossPayout === request.maxGrossPayout);
    if (accepted.length !== 1) throw new Error('No unique canonical wager acceptance was found.');

    return {
      transactionHash: receipt.transactionHash,
      wagerId: accepted[0].args.wagerId,
      reservedLiability: accepted[0].args.reservedLiability,
      paramsHash,
    };
  }
}

export class DiceReceiptError extends Error {
  constructor(message: string, readonly terminal: boolean) {
    super(message);
  }
}
