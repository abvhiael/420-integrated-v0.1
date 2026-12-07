import test from 'node:test';
import assert from 'node:assert/strict';
import {readFile} from 'node:fs/promises';
import vm from 'node:vm';

const app = await readFile(new URL('../public/app.js', import.meta.url), 'utf8');
function harness() {
  const nodes=new Map(), pending=[];
  function element() {
    return {textContent:'',children:[],hidden:true,append(...children){this.children.push(...children);},
      replaceChildren(...children){this.children=children;},addEventListener(_,fn){this.click=fn;}};
  }
  const get=id=>{if(!nodes.has(id))nodes.set(id,element());return nodes.get(id);};
  const timers=new Map();
  let next=0;
  const context=vm.createContext({AbortSignal,setTimeout(fn){timers.set(++next,fn);return next;},clearTimeout(id){timers.delete(id);},document:{getElementById:get,createElement:element},fetch:path=>{
    assert.equal(path,'/v1/overview');
    return new Promise(resolve=>pending.push(resolve));
  }});
  vm.runInContext(app,context);
  return {get,pending,expire:()=>[...timers.values()].forEach(fn=>fn()),refresh:()=>get('refresh').click()};
}
function response(height) {
  return {ok:true,json:async()=>({ready:true,status:{stale:false,chainId:420,indexedHeight:height,finalityMode:'head',freshUntil:new Date(Date.now()+60000).toISOString()},
    metrics:[{label:'Indexed height',value:String(height),unit:'blocks',provenance:{source:'420Indexer',indexedHeadHash:'hash'},
      methodology:{id:'indexed-height',version:'v1'},window:{kind:'point'}}]})};
}
const flush=()=>new Promise(resolve=>setImmediate(resolve));

test('dashboard clears a failed projection and recovers with one coherent generation',async()=>{
  const h=harness();
  h.pending.shift()(response(100));
  await flush();
  assert.equal(h.get('metricGrid').children[0].children[1].textContent,'100 blocks');
  assert.equal(h.get('finalizedHeight').textContent,'—');
  const outage=h.refresh();
  h.pending.shift()({ok:false,json:async()=>({ready:false})});
  await outage;
  assert.equal(h.get('metricGrid').children.length,0);
  assert.equal(h.get('indexedHeight').textContent,'—');
  assert.match(h.get('readiness').textContent,/unavailable/);
  const recovery=h.refresh();
  h.pending.shift()(response(101));
  await recovery;
  assert.equal(h.get('metricGrid').children[0].children[1].textContent,'101 blocks');
  assert.equal(h.get('backendNotice').hidden,true);
});

test('overlapping dashboard refreshes cannot replace the latest result with older data',async()=>{
  const h=harness();
  const calls=Array.from({length:32},()=>h.refresh());
  h.pending.pop()(response(200));
  await calls.at(-1);
  for(const complete of h.pending.reverse()) complete(response(99));
  await Promise.all(calls);
  assert.equal(h.get('indexedHeight').textContent,'200');
  assert.equal(h.get('metricGrid').children[0].children[1].textContent,'200 blocks');
});

test('an idle dashboard stops displaying values at the projection expiry',async()=>{
  const h=harness();
  h.pending.shift()(response(100));
  await flush();
  h.expire();
  assert.equal(h.get('metricGrid').children.length,0);
  assert.match(h.get('readiness').textContent,/unavailable/);
});
