import test from 'node:test';
import assert from 'node:assert/strict';
import { createServer } from 'node:http';
import { once } from 'node:events';
import { createPrivateCiphertextHandler } from '../src/privateCiphertextHttp.js';
import { createMessagingDevice, createPrivateMessagingStorage, PrivateMessagingClient } from '../../../bong-goggles/web/core/messaging-private.js';
import { notificationCandidatesForEvent } from '../../bong-goggles-indexer-v1/src/notificationPipeline.js';
import { normalizeThread } from '../../../bong-goggles/web/core/messaging.js';

const address = n => '0x' + n.repeat(40);
const id = n => '0x' + n.repeat(64);
const alice = address('a'), bob = address('b'), outsider = address('c');
const conversationId = id('1'), messageId = id('2');
const envelopeRegistry = address('d'), receiptRegistry = address('e');
const privateText = 'synthetic private draft';
const privateName = 'private-attachment.txt';

test('two local devices encrypt, commit through Wallet, retrieve and acknowledge privately', async t => {
  const logCalls = ["log", "info", "warn", "error"].map(method => t.mock.method(console, method, () => {}));
  const keys = new Map([[alice, await createMessagingDevice()], [bob, await createMessagingDevice()]]);
  assert.equal(keys.get(alice).agreementKey.extractable, false);
  const blobs = new Map(), transactions = [], publicApi = [];
  const sessions = new Map([['alice-session', alice], ['bob-session', bob], ['outsider-session', outsider]]);
  let blocked = false, epoch = id('3'), sequence = 1, envelope, attempts = 0, rejectWallet = false;
  const handler = createPrivateCiphertextHandler({
    authenticate: req => sessions.get(req.headers.authorization),
    canAccess: ({ account, conversationId: reference, method }) =>
      !blocked && reference === conversationId && keys.has(account) && (method === 'PUT' || Boolean(envelope)),
    storage: {
      get: (ref, digest) => blobs.get(ref + digest),
      put: (ref, digest, bytes) => {
        if (++attempts === 1) throw new Error('temporary storage outage');
        blobs.set(ref + digest, bytes);
      },
    },
  });
  const server = createServer((req, res) => handler(req, res));
  server.listen(0, '127.0.0.1');
  t.after(() => server.close());
  await once(server, 'listening');
  const base = 'http://127.0.0.1:' + server.address().port;
  const storageFor = authorization => createPrivateMessagingStorage({
    request: (path, options) => fetch(base + path, options), authHeaders: () => ({ authorization }),
  });
  const clientFor = (account, peer, session) => new PrivateMessagingClient({
    account, chainId: '420', device: keys.get(account), envelopeRegistry, receiptRegistry, storage: storageFor(session),
    readContext: async ref => ({ conversationId: ref, chainId: '420', active: true, blocked, epoch, peer,
      peerPublicKey: keys.get(peer).publicKey, devicePublicKey: keys.get(account).publicKey, nextSequence: sequence }),
    readEnvelope: async () => envelope,
    wallet: { request: async ({ method, params }) => {
      if (method === 'eth_chainId') return '0x1a4';
      if (method === 'eth_accounts') return [account];
      assert.equal(method, 'eth_sendTransaction');
      if (rejectWallet) throw new Error('Wallet rejected');
      const [tx] = params;
      assert.equal(tx.from, account);
      transactions.push(tx);
      if (tx.to === envelopeRegistry) {
        assert.equal(tx.data.slice(0, 10), '0xfa6b357d');
        assert.equal(tx.data.length, 10 + 64 * 5);
        const digest = '0x' + tx.data.slice(-64);
        assert.equal(tx.data.slice(-128, -64), digest.slice(2));
        envelope = { conversationId, messageId, sender: account, sequence: sequence++, envelopeHash: digest,
          storageRefHash: digest };
        publicApi.push(envelope);
      } else {
        assert.equal(tx.to, receiptRegistry);
        assert.equal(tx.data.slice(0, 10), '0x2f2b120a');
        assert.equal(account, bob);
        assert.equal(tx.data.length, 10 + 64 * 3);
      }
      return id('4');
    } },
  });
  const sender = clientFor(alice, bob, 'alice-session');
  const recipient = clientFor(bob, alice, 'bob-session');
  assert.equal(await sender.send(conversationId, privateText, {
    name: privateName, bytes: new Uint8Array([1, 2, 3]),
  }), id('4'));
  assert.equal(attempts, 2);
  assert.equal(transactions.length, 1);
  assert.equal((await fetch(base + '/api/private-messenger/' + conversationId + '/' + envelope.envelopeHash)).status, 401);
  await assert.rejects(storageFor('outsider-session').get({ conversationId, digest: envelope.envelopeHash }), /unavailable/);

  const received = await recipient.receive(conversationId, messageId, { markRead: true });
  assert.deepEqual(received.content, { message: privateText, attachment: { name: privateName, bytes: '010203' } });
  assert.ok(transactions[1].data.endsWith('1'.padStart(64, '0')));
  const indexProjection = normalizeThread({
    conversation: { a: alice, b: bob, requestedBy: alice, state: 'ACTIVE', conversationId },
    viewer: bob, envelopes: publicApi, currentEligibility: true, deviceReady: true, epochCurrent: true,
  });
  const notifications = notificationCandidatesForEvent({
    chainId: 420, blockNumber: 1, blockHash: id('5'), transactionIndex: 0,
    transactionHash: id('4'), logIndex: 0, eventName: 'EnvelopeCommitted', args: envelope,
  }, {
    privateContext: { contextId: id('6'), messengerConversationId: conversationId, a: alice, b: bob, exists: true },
    messageNotificationPolicy: { senderActive: true, recipientActive: true, blockedEither: false,
      notificationsMuted: false, conversationActive: true, canSend: true },
  });
  assert.equal(notifications.length, 1);
  assert.equal(notifications[0].recipient, bob);
  const exported = JSON.stringify({ transactions, publicApi, indexProjection, notifications });
  for (const marker of [privateText, privateName, Buffer.from(privateText).toString('hex'), 'alice-session', 'privateKey']) {
    assert.ok(!exported.includes(marker));
  }
  const stored = blobs.get(conversationId + envelope.envelopeHash);
  assert.ok(!stored.includes(Buffer.from(privateText)) && !stored.includes(Buffer.from(privateName)));

  blocked = true;
  await assert.rejects(sender.send(conversationId, privateText), /authorization denied/);
  await assert.rejects(recipient.receive(conversationId, messageId), /authorization denied/);
  blocked = false;
  epoch = id('5');
  await assert.rejects(recipient.receive(conversationId, messageId));
  epoch = id('3');
  rejectWallet = true;
  await assert.rejects(sender.send(conversationId, privateText), /Wallet rejected/);
  rejectWallet = false;
  recipient.device = null;
  await assert.rejects(recipient.receive(conversationId, messageId), /device unavailable/);
  assert.equal(transactions.length, 2);
  assert.ok(logCalls.every(mock => mock.mock.callCount() === 0));
});
