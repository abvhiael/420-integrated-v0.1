import { normalizeChainId } from './wallet-session.js';

const encoder = new TextEncoder();
const decoder = new TextDecoder('utf-8', { fatal: true });
export const MAX_PRIVATE_MESSAGE_BYTES = 1024 * 1024;
const idPattern = /^0x[0-9a-f]{64}$/;
const addressPattern = /^0x[0-9a-f]{40}$/;
const hex = bytes => Array.from(bytes, byte => byte.toString(16).padStart(2, '0')).join('');
const word = value => value.slice(2).padStart(64, '0');
const integer = value => value.toString(16).padStart(64, '0');
const hash = async bytes => '0x' + hex(new Uint8Array(await crypto.subtle.digest('SHA-256', bytes)));

export async function createMessagingDevice() {
  const keys = await crypto.subtle.generateKey({ name: 'ECDH', namedCurve: 'P-256' }, false, ['deriveBits']);
  return { agreementKey: keys.privateKey, publicKey: new Uint8Array(await crypto.subtle.exportKey('raw', keys.publicKey)) };
}

function binding(context, sender, recipient, sequence) {
  if (!idPattern.test(context.conversationId) || !idPattern.test(context.epoch)
      || !addressPattern.test(sender) || !addressPattern.test(recipient) || sender === recipient
      || !Number.isSafeInteger(sequence) || sequence < 1) throw new Error('invalid messaging binding');
  return encoder.encode(JSON.stringify(['420Messenger private envelope v1', normalizeChainId(context.chainId),
    context.conversationId, context.epoch, sender, recipient, sequence]));
}

async function messageKey(device, peerKey, aad) {
  const publicKey = await crypto.subtle.importKey('raw', peerKey, { name: 'ECDH', namedCurve: 'P-256' }, false, []);
  const bits = await crypto.subtle.deriveBits({ name: 'ECDH', public: publicKey }, device.agreementKey, 256);
  try {
    const material = await crypto.subtle.importKey('raw', bits, 'HKDF', false, ['deriveKey']);
    return await crypto.subtle.deriveKey({ name: 'HKDF', hash: 'SHA-256', salt: aad,
      info: encoder.encode('420Messenger AES-GCM v1') }, material, { name: 'AES-GCM', length: 256 }, false,
    ['encrypt', 'decrypt']);
  } finally {
    new Uint8Array(bits).fill(0);
  }
}

export class PrivateMessagingClient {
  #sending = false;

  constructor({ account, chainId, device, wallet, storage, readContext, readEnvelope, envelopeRegistry, receiptRegistry }) {
    if (!addressPattern.test(account) || !addressPattern.test(envelopeRegistry) || !addressPattern.test(receiptRegistry)) {
      throw new Error('invalid messaging deployment');
    }
    Object.assign(this, { account, chainId: normalizeChainId(chainId), device, wallet, storage, readContext,
      readEnvelope, envelopeRegistry, receiptRegistry });
  }

  async context(conversationId) {
    if (!this.device?.agreementKey) throw new Error('messaging device unavailable');
    const state = await this.readContext(conversationId, this.account);
    if (!state || !state.active || state.blocked || state.conversationId !== conversationId
        || normalizeChainId(state.chainId) !== this.chainId || !addressPattern.test(state.peer)) {
      throw new Error('private messaging authorization denied');
    }
    if (!(state.devicePublicKey instanceof Uint8Array) || !(state.peerPublicKey instanceof Uint8Array)
        || hex(state.devicePublicKey) !== hex(this.device.publicKey)) throw new Error('messaging device epoch stale');
    return state;
  }

  async submit(to, data) {
    const [network, accounts] = await Promise.all([
      this.wallet.request({ method: 'eth_chainId' }), this.wallet.request({ method: 'eth_accounts' }),
    ]);
    if (normalizeChainId(network) !== this.chainId || accounts[0]?.toLowerCase() !== this.account) {
      throw new Error('messaging Wallet identity changed');
    }
    const tx = await this.wallet.request({ method: 'eth_sendTransaction', params: [{ from: this.account, to, data }] });
    if (!idPattern.test(tx)) throw new Error('invalid Wallet transaction reference');
    return tx;
  }

  async send(conversationId, message, attachment = null) {
    if (this.#sending) throw new Error('messaging send already in progress');
    this.#sending = true;
    try {
      if (typeof message !== 'string' || message.length > MAX_PRIVATE_MESSAGE_BYTES
          || (attachment && (!(attachment.bytes instanceof Uint8Array)
            || attachment.bytes.length > MAX_PRIVATE_MESSAGE_BYTES / 2 || typeof attachment.name !== 'string'
            || attachment.name.length > 255))) throw new Error('invalid private message');
      const state = await this.context(conversationId);
      const sequence = state.nextSequence;
      const aad = binding(state, this.account, state.peer, sequence);
      const plain = encoder.encode(JSON.stringify({ message, attachment: attachment ? {
        name: attachment.name, bytes: hex(attachment.bytes),
      } : null }));
      if (plain.length + 28 > MAX_PRIVATE_MESSAGE_BYTES) {
        plain.fill(0);
        throw new Error('private message exceeds size limit');
      }
      const nonce = crypto.getRandomValues(new Uint8Array(12));
      let encrypted;
      try {
        const key = await messageKey(this.device, state.peerPublicKey, aad);
        encrypted = new Uint8Array(await crypto.subtle.encrypt({ name: 'AES-GCM', iv: nonce,
          additionalData: aad }, key, plain));
      } finally {
        plain.fill(0);
      }
      const bytes = new Uint8Array(nonce.length + encrypted.length);
      bytes.set(nonce);
      bytes.set(encrypted, nonce.length);
      const digest = await hash(bytes);
      await this.storage.put({ conversationId, digest, bytes });
      const latest = await this.context(conversationId);
      if (latest.epoch !== state.epoch || latest.nextSequence !== sequence || latest.peer !== state.peer
          || hex(latest.peerPublicKey) !== hex(state.peerPublicKey)) throw new Error('messaging state changed during upload');
      return await this.submit(this.envelopeRegistry,
        '0xfa6b357d' + word(this.account) + word(conversationId) + integer(sequence) + word(digest) + word(digest));
    } finally {
      this.#sending = false;
    }
  }

  async receive(conversationId, messageId, { markRead = false } = {}) {
    if (!idPattern.test(messageId) || typeof markRead !== 'boolean') throw new Error('invalid messaging receipt');
    const state = await this.context(conversationId);
    const envelope = await this.readEnvelope(messageId);
    if (envelope.messageId !== messageId || envelope.conversationId !== conversationId || envelope.sender !== state.peer
        || !idPattern.test(envelope.envelopeHash) || envelope.storageRefHash !== envelope.envelopeHash) {
      throw new Error('private envelope identity mismatch');
    }
    const bytes = await this.storage.get({ conversationId, digest: envelope.storageRefHash });
    if (!(bytes instanceof Uint8Array) || bytes.length < 28 || bytes.length > MAX_PRIVATE_MESSAGE_BYTES
        || await hash(bytes) !== envelope.envelopeHash) throw new Error('private envelope integrity mismatch');
    const latest = await this.context(conversationId);
    if (latest.epoch !== state.epoch || latest.peer !== state.peer || hex(latest.peerPublicKey) !== hex(state.peerPublicKey)) {
      throw new Error('messaging state changed during download');
    }
    const aad = binding(latest, envelope.sender, this.account, envelope.sequence);
    const key = await messageKey(this.device, latest.peerPublicKey, aad);
    const plain = await crypto.subtle.decrypt({ name: 'AES-GCM', iv: bytes.subarray(0, 12),
      additionalData: aad }, key, bytes.subarray(12));
    let content;
    try {
      const value = JSON.parse(decoder.decode(plain));
      if (typeof value?.message !== 'string' || (value.attachment !== null
          && (typeof value.attachment?.name !== 'string' || value.attachment.name.length > 255
            || typeof value.attachment.bytes !== 'string' || !/^(?:[0-9a-f]{2})*$/.test(value.attachment.bytes)))) {
        throw new Error('invalid private message format');
      }
      content = { message: value.message, attachment: value.attachment && {
        name: value.attachment.name, bytes: value.attachment.bytes,
      } };
    } finally {
      new Uint8Array(plain).fill(0);
    }
    const receiptTransaction = await this.submit(this.receiptRegistry,
      '0x2f2b120a' + word(this.account) + word(messageId) + integer(Number(markRead)));
    return { content, receiptTransaction };
  }
}

export function createPrivateMessagingStorage({ request = globalThis.fetch, authHeaders = () => ({}) } = {}) {
  async function transfer(method, { conversationId, digest, bytes }) {
    if (!idPattern.test(conversationId) || !idPattern.test(digest)) throw new Error('invalid private storage reference');
    const path = '/api/private-messenger/' + conversationId + '/' + digest;
    const options = {
      method, credentials: 'same-origin', cache: 'no-store', redirect: 'error',
      headers: { ...await authHeaders(), ...(method === 'PUT' ? { 'Content-Type': 'application/octet-stream' } : {}) },
      body: bytes,
    };
    let response = await request(path, options);
    if (method === 'PUT' && response.status === 503) {
      await response.body?.cancel();
      response = await request(path, options);
    }
    if (!response.ok) throw new Error('private messaging storage unavailable');
    if (method === 'PUT') return;
    const length = Number(response.headers.get('content-length'));
    if (!Number.isSafeInteger(length) || length < 28 || length > MAX_PRIVATE_MESSAGE_BYTES) {
      await response.body?.cancel();
      throw new Error('invalid private envelope size');
    }
    const reader = response.body.getReader();
    const result = new Uint8Array(length);
    let written = 0;
    try {
      for (;;) {
        const { done, value } = await reader.read();
        if (done) break;
        if (written + value.length > length) throw new Error('invalid private envelope size');
        result.set(value, written);
        written += value.length;
      }
    } finally {
      await reader.cancel();
    }
    if (written !== length) throw new Error('invalid private envelope size');
    return result;
  }

  return { put: input => transfer('PUT', input), get: input => transfer('GET', input) };
}
