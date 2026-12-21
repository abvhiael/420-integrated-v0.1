import {parentPort} from 'node:worker_threads';
globalThis.self={postMessage:v=>parentPort.postMessage(v)};
await import('../core/go-bot-worker.js');
parentPort.on('message',data=>self.onmessage({data}));
