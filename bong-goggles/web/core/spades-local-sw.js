// Scoped to the dedicated local game route. Never intercept account or other app navigation.
const CACHE='bonggoggles-spades-local-v1';
const PAGE='/games/spades/play/';
const CORE=['spades-ai.js','spades-ai-worker.js','spades-ai-runtime.js','spades-local-entry.js','spades-local-ui.js','spades-local.js','spades-tabletop.js','spades-match.js','spades-deck.js','spades-bidding.js','spades-trick.js','spades-score.js','spades-settlement.js','spades-art.js','spades.css','spades-art.json'].map(p=>'/core/'+p);
const AI=["spades-ai-worker.js","spades-ai.js","spades-deck.js","spades-trick.js","spades-bidding.js","spades-score.js"].map(p=>PAGE+'ai/'+p);
self.addEventListener('install',e=>e.waitUntil((async()=>{
 const manifest=await fetch('/core/spades-art.json',{cache:'reload'}).then(r=>{if(!r.ok)throw Error('Spades asset manifest unavailable');return r.json();});
 const assets=Object.keys(manifest.assets).map(p=>'/assets/games/spades/'+p);
 const cache=await caches.open(CACHE);
 // Small batches bound concurrent connections. Never announce offline readiness until all assets are cached.
 const paths=[PAGE,...CORE,...AI,...assets];for(let i=0;i<paths.length;i+=12)await cache.addAll(paths.slice(i,i+12).map(p=>new Request(p,{cache:'reload'})));
 await self.skipWaiting();
})()));
self.addEventListener('activate',e=>e.waitUntil((async()=>{for(const k of await caches.keys())if(k.startsWith('bonggoggles-spades-local-')&&k!==CACHE)await caches.delete(k);await self.clients.claim();})()));
self.addEventListener('fetch',e=>{
 const u=new URL(e.request.url);if(e.request.method!=='GET'||u.origin!==self.location.origin)return;
 if(e.request.mode==='navigate'&&u.pathname===PAGE){e.respondWith(caches.open(CACHE).then(c=>c.match(PAGE)).then(r=>r??fetch(e.request)));return;}
 if(CORE.includes(u.pathname)||AI.includes(u.pathname)||u.pathname.startsWith('/assets/games/spades/'))e.respondWith(caches.open(CACHE).then(c=>c.match(u.pathname)).then(r=>r??fetch(e.request)));
});
