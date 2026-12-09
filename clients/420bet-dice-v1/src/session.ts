import type { Hex } from 'viem';
import type { PlaceDiceWagerRequest, PlacedDiceWager } from './client.js';

export type PendingDiceWager = { request: PlaceDiceWagerRequest; hash?: Hex };
type Session = { pending?: PendingDiceWager; latest?: PendingDiceWager & { placed: PlacedDiceWager } };

export class DiceSessionJournal {
  constructor(private readonly storage: Storage, readonly key: string) {}

  read(): Session {
    const raw = this.storage.getItem(this.key);
    if (!raw) return {};
    return JSON.parse(raw, (_key, value) => (
      typeof value === 'string' && /^\d+n$/.test(value) ? BigInt(value.slice(0, -1)) : value
    )) as Session;
  }

  write(value: Session): void {
    this.storage.setItem(this.key, JSON.stringify(value, (_key, entry) => (
      typeof entry === 'bigint' ? `${entry}n` : entry
    )));
  }

  run<T>(operation: () => Promise<T>): Promise<T> {
    return navigator.locks.request(this.key, { ifAvailable: true }, async lock => {
      if (!lock) throw new Error('Dice is already processing a transaction in another tab.');
      return operation();
    });
  }
}

export function matchesDiceWallet(accounts: unknown, chain: unknown, account: string, chainId: number): boolean {
  return Array.isArray(accounts) && typeof accounts[0] === 'string'
    && accounts[0].toLowerCase() === account.toLowerCase()
    && typeof chain === 'string' && /^0x[0-9a-f]+$/i.test(chain) && BigInt(chain) === BigInt(chainId);
}

export function matchesDiceRelease(route: URLSearchParams, chainId: number, deploymentSha256?: string): boolean {
  return route.get('mode') === 'funded' && /^[a-f0-9]{64}$/.test(deploymentSha256 ?? '')
    && route.get('release') === deploymentSha256 && route.get('chain') === String(chainId);
}
