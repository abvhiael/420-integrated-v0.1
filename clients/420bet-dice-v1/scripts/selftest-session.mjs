import assert from 'node:assert/strict';
import { createServer } from 'vite';
import { encodeAbiParameters, encodeEventTopics, zeroAddress, zeroHash } from 'viem';

const server = await createServer({ configFile: false, server: { middlewareMode: true, ws: false }, appType: 'custom' });
try {
  const { DiceSessionJournal, matchesDiceRelease, matchesDiceWallet } = await server.ssrLoadModule('/src/session.ts');
  const release = 'a'.repeat(64);
  const route = new URLSearchParams({ mode: 'funded', chain: '31337', release });
  assert.equal(matchesDiceRelease(route, 31337, release), true);
  assert.equal(matchesDiceRelease(route, 1, release), false);
  assert.equal(matchesDiceRelease(route, 31337, 'b'.repeat(64)), false);
  assert.equal(matchesDiceRelease(route, 31337), false);
  assert.equal(matchesDiceRelease(new URLSearchParams(), 31337, release), false);
  const { DicePlayerController420 } = await server.ssrLoadModule('/src/controller.ts');
  const { DiceV1Client420, CANONICAL_DICE_VERSION } = await server.ssrLoadModule('/src/client.ts');
  const { wagerRouterAbi } = await server.ssrLoadModule('/src/abis.ts');
  const address = digit => '0x' + digit.repeat(40);
  const hash = digit => '0x' + digit.repeat(64);
  const player = address('1'), router = address('2');
  const journalKey = 'dice-test:31337:' + player;
  const persistence = new Map();
  const storage = { getItem: key => persistence.get(key), setItem: (key, value) => persistence.set(key, value) };
  let locked = false;
  const locks = { async request(_key, _options, action) {
    if (locked) return action(null);
    locked = true;
    try { return await action({}); } finally { locked = false; }
  } };
  Object.defineProperty(globalThis, 'navigator', { configurable: true, value: { locks } });

  let accounts = [player], chain = '0x7a69', mode, broadcasts = 0, sent, receiptCalls = 0;
  const publicClient = {
    async readContract({ functionName }) {
      if (functionName === 'hashParams') return hash('a');
      if (functionName === 'quoteGross') return 20n;
      if (functionName === 'snapshot') return { paramsMatch: true, wager: { player, gameVersionId: CANONICAL_DICE_VERSION, stake: 10n, maxGrossPayout: 20n }, resultAvailable: false, settlementExists: false };
      throw Error(functionName);
    },
    async waitForTransactionReceipt({ hash: requested, onReplaced }) {
      receiptCalls++;
      if (mode === 'offline') throw Error('Receipt temporarily unavailable');
      if (mode === 'replacement') onReplaced({ reason: 'repriced', transaction: { hash: hash('b') } });
      const topics = encodeEventTopics({
        abi: wagerRouterAbi, eventName: 'WagerAcceptanceCompleted',
        args: { wagerId: hash('c'), player, gameVersionId: CANONICAL_DICE_VERSION },
      });
      const data = encodeAbiParameters(
        [{ type: 'bytes32' }, ...Array.from({ length: 4 }, () => ({ type: 'uint256' }))],
        [zeroHash, 10n, 20n, 10n, 1n],
      );
      return { status: 'success', transactionHash: mode === 'replacement' ? hash('b') : requested, logs: [{ address: router, topics, data }] };
    },
    async getTransaction() {
      return { from: player, to: sent.to, input: sent.data, value: sent.value };
    },
  };
  const walletClient = {
    account: { address: player },
    async sendTransaction(transaction) {
      broadcasts++;
      if (mode === 'reject') throw Object.assign(Error('User rejected'), { code: 4001 });
      if (mode === 'unknown') throw Error('Wallet connection lost');
      sent = transaction;
      return hash('d');
    },
  };
  const client = new DiceV1Client420(publicClient, walletClient, {
    dice: router, diceView: router, wagerRouter: router, vault: router, asset: zeroAddress,
  }, async () => {
    if (!matchesDiceWallet(accounts, chain, player, 31337)) throw Error('Wallet changed');
  });
  const makeController = (key = journalKey) => new DicePlayerController420(
    client, { operatorId: hash('e'), gameVersionId: CANONICAL_DICE_VERSION, correlationKey: () => zeroHash, deadlineSeconds: 300n },
    async () => ({ authorized: true }), new DiceSessionJournal(storage, key),
  );
  const controller = makeController();
  await controller.connect();
  controller.setBetDraft({ stake: 10n });
  accounts = [address('3')];
  await assert.rejects(controller.submit(), /Wallet changed/);
  accounts = [player];
  chain = '0x1';
  await assert.rejects(controller.submit(), /Wallet changed/);
  assert.equal(broadcasts, 0);
  chain = '0x7a69';

  mode = 'reject';
  await assert.rejects(controller.submit(), /User rejected/);
  assert.equal(controller.hasPendingSubmission, false);

  mode = 'offline';
  const first = controller.submit();
  await assert.rejects(controller.submit(), /already in progress/);
  await assert.rejects(first, /temporarily unavailable/);
  assert.equal(controller.hasPendingSubmission, true);
  assert.equal(broadcasts, 2);

  const resumed = makeController();
  mode = 'replacement';
  await resumed.connect();
  assert.equal(resumed.state.active.transactionHash, hash('b'));
  assert.equal(resumed.state.active.wagerId, hash('c'));
  assert.equal(resumed.hasPendingSubmission, false);
  assert.equal(receiptCalls, 2);
  assert.equal(broadcasts, 2);
  const reloaded = makeController();
  await reloaded.connect();
  assert.equal(reloaded.state.active.wagerId, hash('c'));
  assert.equal(reloaded.state.error, undefined);
  reloaded.setBetDraft({ stake: 10n });
  mode = 'unknown';
  await assert.rejects(reloaded.submit(), /connection lost/);
  assert.equal(reloaded.hasPendingSubmission, true);
  await assert.rejects(reloaded.submit(), /Recover the pending/);
  const other = makeController('dice-test:1:' + address('3'));
  await other.connect();
  assert.equal(other.state.active, undefined);
  console.log('Dice wallet identity, rejection, duplicate submission, replacement and restart recovery PASS');
} finally {
  await server.close();
}
