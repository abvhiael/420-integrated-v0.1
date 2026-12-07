import { createHash } from 'node:crypto';

const ROUTE = /^\/api\/private-messenger\/(0x[0-9a-f]{64})\/(0x[0-9a-f]{64})$/;
const MAX_BYTES = 1024 * 1024;

export function createPrivateCiphertextHandler({ authenticate, canAccess, storage }) {
  if (typeof authenticate !== 'function' || typeof canAccess !== 'function'
      || typeof storage?.get !== 'function' || typeof storage?.put !== 'function') {
    throw new Error('private storage requires authenticated authorization and a blob store');
  }
  return async (request, response) => {
    response.setHeader('Cache-Control', 'private, no-store');
    response.setHeader('X-Content-Type-Options', 'nosniff');
    const finish = status => { response.statusCode = status; response.end(); };
    const route = ROUTE.exec(request.url);
    if (!route || !['GET', 'PUT'].includes(request.method)) return finish(404);
    const [, conversationId, digest] = route;
    try {
      const account = await authenticate(request);
      if (typeof account !== 'string' || !/^0x[0-9a-f]{40}$/.test(account)) return finish(401);
      if (await canAccess({ account, conversationId, digest, method: request.method }) !== true) return finish(403);
      if (request.method === 'GET') {
        const bytes = await storage.get(conversationId, digest);
        if (!bytes) return finish(404);
        response.setHeader('Content-Type', 'application/octet-stream');
        response.setHeader('Content-Length', bytes.length);
        response.end(bytes);
        return;
      }
      const length = Number(request.headers['content-length']);
      if (request.headers['content-type'] !== 'application/octet-stream') return finish(415);
      if (!Number.isSafeInteger(length) || length < 28 || length > MAX_BYTES) return finish(413);
      const chunks = [];
      let received = 0;
      for await (const chunk of request) {
        received += chunk.length;
        if (received > length) return finish(413);
        chunks.push(chunk);
      }
      const bytes = Buffer.concat(chunks);
      if (received !== length || '0x' + createHash('sha256').update(bytes).digest('hex') !== digest) return finish(400);
      if (await canAccess({ account, conversationId, digest, method: 'PUT' }) !== true) return finish(403);
      await storage.put(conversationId, digest, bytes);
      return finish(204);
    } catch {
      return finish(503);
    }
  };
}
