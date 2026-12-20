import {createHash} from 'node:crypto';import test from 'node:test';import assert from 'node:assert/strict';import {readFile,writeFile} from 'node:fs/promises';import {replay,validate,canonical,rulesHash,apply,create,classifyTerritory,unconditionalAlive,article7Proof,article7NoncaptureProof,article7RecursiveLocalProof,article7LocalModel,article7BestFirstProof,article7PermanentOccupationProof,article7OccupationFrom,article7SekiCollapseProof,article7ScoringReview,placement,group} from '../core/go-engine.js';
const {cases}=JSON.parse(await readFile(new URL('../../../docs/games/classics/GO-3-fixtures.json',import.meta.url)));
test('GO-3 shared fixture replay and hash',async()=>{const results=[];for(const f of cases){const s=replay(f,f.actions);assert.deepEqual(s.captures,f.captures,f.name);assert.equal(s.phase,f.phase);if(f.scores!==undefined)assert.deepEqual(s.scores,f.scores,f.name);if(f.winner!==undefined)assert.equal(s.winner,f.winner);assert.ok(validate(s));results.push(JSON.parse(canonical(s)))}const payload=JSON.stringify({hash:await rulesHash(),states:results});if(process.env.GO3_PARITY_OUT)await writeFile(process.env.GO3_PARITY_OUT,payload+'\n','utf8')});
test('occupied and out of turn actions rejected without mutation',()=>{const s=apply(create(),{type:'place',actor:1,point:0});assert.throws(()=>apply(s,{type:'place',actor:2,point:0}));assert.throws(()=>apply(s,{type:'pass',actor:1}));assert.equal(s.history.length,1)});

test('Article 7 ordinary pass does not waive specific ko prohibition',()=>{const f=cases.find(x=>x.name==='Article 7 ko-specific pass and recapture');const start=replay(f,f.actions.slice(0,10));assert.deepEqual(start.confirmationBans[1],[0]);assert.throws(()=>apply(start,{type:'confirm-place',actor:2,point:0}));const p=apply(start,{type:'confirm-pass',actor:2});const q=apply(p,{type:'confirm-pass',actor:1});assert.throws(()=>apply(q,{type:'confirm-place',actor:2,point:0}));assert.deepEqual(q.board,start.board);assert.deepEqual(q.captures,[0,0])});

test('GO-3 maximum legal history, not merely packed bytes',()=>{
 const h=[{type:'pass',actor:1},{type:'pass',actor:2},{type:'confirm-start',actor:1}];
 while(h.length<4096)h.push({type:'confirm-pass',actor:(h.length-3)%2?1:2});
 const s=replay({},h);assert.equal(s.history.length,4096);assert.equal(s.phase,'finished');assert.equal(s.reason,'journal-capacity');assert.equal(s.winner,0);assert.ok(validate(s));assert.throws(()=>apply(s,{type:'confirm-end',actor:1}));
 const prior=replay({},h.slice(0,-1));assert.equal(prior.phase,'confirmation');const resigned=apply(prior,{type:'resign',actor:1});assert.equal(resigned.reason,'resign');assert.equal(resigned.winner,2);
});
test('triple ko requires bilateral no-result; snapback is not simple ko',()=>{
 const triple=cases.find(x=>x.name==='three independent kos repeat the whole board');
 const cycle=replay(triple,triple.actions.slice(0,-2));assert.equal(cycle.phase,'cycle');assert.equal(cycle.cycle,true);
 const one=apply(cycle,{type:'noresult',actor:1});assert.equal(one.phase,'cycle');assert.equal(apply(one,{type:'noresult',actor:2}).reason,'no-result');
 const snap=cases.find(x=>x.name==='snapback captures two stones');
 const before=replay(snap,snap.actions.slice(0,-1));assert.equal(before.ko,-1);assert.deepEqual(replay(snap,snap.actions).captures,[1,2]);
});

test('Article 8 dame, seki eyes and Article 10 nonremovable dead stones',()=>{
 const s=structuredClone(create());s.board[1]=s.board[19]=s.board[20]=1;s.board[359]=s.board[360]=2;
 let c=classifyTerritory(s);assert.equal(c.cells[0],8);assert.equal(c.cells[1],3);assert.equal(c.cells[180],7);assert.deepEqual(c.scores,[0,13]);
 s.board[2]=2;s.dead=[2];c=classifyTerritory(s);assert.deepEqual(c.removed,[]);assert.equal(c.cells[2],11);assert.deepEqual(c.scores,[0,13]);
 s.board[359]=s.board[360]=0;c=classifyTerritory(s);assert.deepEqual(c.removed,[2]);assert.equal(c.cells[2],5);assert.deepEqual(c.scores,[718,13]);
});

test('conservative unconditional life requires two distinct vital regions',()=>{
 const points=[1,360,3,359,19,358,20,357,21,356,22];
 const actions=points.map((point,i)=>({type:'place',actor:i%2+1,point}));
 actions.push({type:'pass',actor:2},{type:'pass',actor:1});
 const s=replay({},actions),live=unconditionalAlive(s.board);
 for(const p of [1,3,19,20,21,22])assert.equal(live[p],true);
 assert.equal(live[360],false);assert.throws(()=>apply(s,{type:'dead',actor:2,point:1}));
 const broken=s.board.slice();broken[21]=0;assert.equal(unconditionalAlive(broken)[1],false);
});

test('official Article 12 triple-ko round-robin and long-life cycles',()=>{for(const f of cases.filter(x=>x.name.startsWith('official Article 12'))){const before=replay(f,f.actions.slice(0,f.source.setupActions));const cycle=replay(f,f.actions.slice(0,-2));assert.equal(cycle.phase,'cycle',f.name);assert.deepEqual(cycle.board,before.board,f.name);assert.equal(cycle.cycle,true);const one=apply(cycle,{type:'noresult',actor:1});assert.equal(one.phase,'cycle');assert.equal(apply(one,{type:'noresult',actor:2}).reason,'no-result');const resumed=apply(one,{type:'resume',actor:2});assert.equal(resumed.phase,'active');assert.equal(resumed.cycle,false);assert.deepEqual(resumed.accepted,[false,false]);assert.deepEqual(resumed.board,cycle.board);assert.throws(()=>apply(cycle,{type:'place',actor:cycle.turn,point:360}));}});

// Owner-authorized GO-3 exception (2026-12-20): retain every reference
// assertion and every proven verdict. Only the exact archived unknowns
// may remain unknown. Contradictions and lost proofs remain failures.
// GO3_STRICT_REFERENCE=1 retains the original exhaustive gate.
function checkArticle7ReferencePolicy(results,baseline,strict=false){
 assert.equal(results.length,112);assert.equal(baseline.length,112);
 assert.equal(baseline.filter(v=>v.actual===v.expected).length,60);
 assert.equal(baseline.filter(v=>v.actual==='unknown').length,52);
 assert.equal(new Set(baseline.map(v=>v.id+':'+v.p)).size,112);
 for(let i=0;i<results.length;i++){
  const a=results[i],b=baseline[i];
  assert.deepEqual([a.id,a.p,a.expected],[b.id,b.p,b.expected],'reference identity changed');
  assert.ok(b.expected==='alive'||b.expected==='dead');
  assert.ok(b.actual===b.expected||b.actual==='unknown');
  assert.ok(a.actual===a.expected||(!strict&&a.actual==='unknown'&&b.actual==='unknown'),'contradiction, unapproved unknown or lost proof: '+a.id+' '+a.p);
 }
}
test('official Article 7 source positions: execute both colors and record proof coverage',async()=>{
 const corpus=JSON.parse(await readFile(new URL('../../../docs/games/classics/GO-3-official-reference.json',import.meta.url)));
 assert.equal(corpus.positions.length,28);assert.equal(new Set(corpus.positions.map(x=>x.id.replace(/[AB]$/,''))).size,26);
 const result=[];let conflicts=0;
 for(const f of corpus.positions){
  const board=Array(361).fill(0);
  f.rows.forEach((row,y)=>[...row].forEach((v,x)=>{assert.ok('BW.'.includes(v));board[y*19+x]=v==='B'?1:v==='W'?2:0}));
  const fixed=Array(361).fill(false);
  for(const p of f.context){assert.ok(board[p],f.id+' context');for(const q of group(board,p).stones)fixed[q]=true}
  for(const {p,status} of f.targets){assert.ok(board[p]&&!fixed[p],f.id+' target '+p);const actual=article7Proof(board,p,fixed);result.push({id:f.id,p,expected:status,actual});if(actual!=='unknown'&&actual!==status)conflicts++}
 }
 if(process.env.GO3_REFERENCE_OUT)await writeFile(process.env.GO3_REFERENCE_OUT,JSON.stringify(result)+'\n','utf8');
 console.log('Article 7 reference coverage',result.length,'proven',result.filter(x=>x.actual===x.expected).length,'unknown',result.filter(x=>x.actual==='unknown').length,'conflicts',conflicts);
 assert.equal(conflicts,0,'a proof must not contradict the official reference');
 const raw=await readFile(new URL('../../../docs/games/classics/GO-3-evidence/local-82fdccf/reference-verdicts.json',import.meta.url));
 assert.equal(createHash('sha256').update(raw).digest('hex'),'d6d3a42b54142ff97511dbd0b1920529e319ef455d2c435677b6a41b39ffd076','authorized baseline integrity');
 checkArticle7ReferencePolicy(result,JSON.parse(raw),process.env.GO3_STRICT_REFERENCE==='1');
 console.log('Article 7 release gate: approved unknowns only; exhaustive gate',result.some(x=>x.actual==='unknown')?'FAIL (nonblocking exception)':'PASS');
});
test('Article 7 permanent capture proof and open-region refusal',()=>{
 const b=Array(361).fill(0);b[0]=1;b[19]=2;b[20]=2;b[2]=2;const fixed=Array(361).fill(false);for(const p of [19,20,2])fixed[p]=true;
 assert.equal(article7Proof(b,0,fixed),'dead');assert.equal(article7Proof(b,0),'unknown');
});

test('official Article 7 example 1 recursive replacement for both colors',async()=>{
 const corpus=JSON.parse(await readFile(new URL('../../../docs/games/classics/GO-3-official-reference.json',import.meta.url)));
 const f=corpus.positions.find(x=>x.id==='1');const board=Array(361).fill(0);
 f.rows.forEach((row,y)=>[...row].forEach((v,x)=>board[y*19+x]=v==='B'?1:v==='W'?2:0));
 const fixed=Array(361).fill(false);for(const p of f.context)for(const q of group(board,p).stones)fixed[q]=true;
 assert.equal(article7Proof(board,1,fixed),'alive','four black stones survive through replacement');
 assert.equal(article7Proof(board,19,fixed),'alive','white survives through a sequence of replacement stones');
});

test('official Article 7 source witness sequences preserve the actual board and distinguish kos',()=>{
 const witness=cases.filter(x=>x.source?.witnessStart!==undefined);
 assert.equal(witness.length,5);
 for(const f of witness){
  const start=replay(f,f.actions.slice(0,f.source.witnessStart));let s=start;
  for(const [i,a] of f.actions.slice(f.source.witnessStart).entries()){
   const before=s;
   if(a.type==='confirm-ko-pass'){
    assert.ok(before.confirmationBans[a.actor-1].includes(a.point));
    assert.throws(()=>apply(before,{type:'confirm-place',actor:a.actor,point:a.point}));
   }
   s=apply(before,a);
   const removed=before.confirmation.flatMap((v,p)=>v&&v!==a.actor&&s.confirmation[p]===0?[p]:[]);
   assert.deepEqual(removed,f.source.expectedCaptures[i],f.name+' step '+i);
   assert.deepEqual(s.board,start.board);
   assert.deepEqual(s.captures,start.captures);
   if(a.type==='confirm-ko-pass')assert.deepEqual(s.confirmationBans[a.actor-1],before.confirmationBans[a.actor-1].filter(p=>p!==a.point));
  }
 }
});
test('official Articles 8 and 10 commentary diagrams',async()=>{
 const corpus=JSON.parse(await readFile(new URL('../../../docs/games/classics/GO-3-official-scoring.json',import.meta.url)));
 assert.equal(corpus.positions.length,7);
 for(const f of corpus.positions){
  const s=structuredClone(create());f.rows.forEach((row,y)=>[...row].forEach((v,x)=>s.board[y*19+x]=v==='B'?1:v==='W'?2:0));s.dead=f.dead;
  const c=classifyTerritory(s);for(const [p,want] of Object.entries(f.cells))assert.equal(c.cells[p],want,'diagram '+f.id+' point '+p);
  assert.deepEqual(c.removed,f.removed,'diagram '+f.id+' prisoners');
 }
});

test('Article 7 noncapture safety strategy and boundary validation',async()=>{
 const corpus=JSON.parse(await readFile(new URL('../../../docs/games/classics/GO-3-official-reference.json',import.meta.url)));
 for(const id of ['2','7-1','11B','13','18']){
  const f=corpus.positions.find(x=>x.id===id);
  const b=Array(361).fill(0);f.rows.forEach((row,y)=>[...row].forEach((v,x)=>b[y*19+x]=v==='B'?1:v==='W'?2:0));
  const fixed=Array(361).fill(false);for(const p of f.context)for(const q of group(b,p).stones)fixed[q]=true;
  const targets={'2':[2,4],'7-1':[0],'11B':[2,7],'13':[0,3,21],'18':[1,19]}[id];
  for(const p of targets){assert.equal(article7NoncaptureProof(b,p,fixed),true,id+' '+p);assert.equal(article7Proof(b,p,fixed),'alive');}
  const mirrored=Array(361).fill(0),mf=Array(361).fill(false);for(let p=0;p<361;p++){mirrored[360-p]=b[p]?3-b[p]:0;mf[360-p]=fixed[p]}
  for(const p of targets)assert.equal(article7NoncaptureProof(mirrored,360-p,mf),true,'color inversion and rotation '+id);
  if(id==='2'){const bad=fixed.slice();bad[f.context[0]]=false;assert.equal(article7NoncaptureProof(b,2,bad),false,'partial boundary string');}
 }
});

test('Article 7 compact recursive proof certifies replacement and forced death',async()=>{
 const corpus=JSON.parse(await readFile(new URL('../../../docs/games/classics/GO-3-official-reference.json',import.meta.url)));
 for(const [id,points] of [['2',[[1,'alive'],[19,'alive']]],['5',[[1,'alive'],[5,'alive']]],['8',[[95,'alive']]],['9',[[0,'dead'],[3,'dead']]],['10',[[0,'alive']]],['11A',[[4,'dead']]],['22',[[2,'alive']]]]){
  const f=corpus.positions.find(x=>x.id===id),b=Array(361).fill(0),fixed=Array(361).fill(false);
  f.rows.forEach((row,y)=>[...row].forEach((v,x)=>b[y*19+x]=v==='B'?1:v==='W'?2:0));
  for(const p of f.context)for(const q of group(b,p).stones)fixed[q]=true;
  for(const [p,want] of points)assert.equal(article7RecursiveLocalProof(b,p,fixed),want,id+' '+p);
 }
});

test('Article 7 compact transitions match canonical capture suicide and ko',async()=>{
 const corpus=JSON.parse(await readFile(new URL('../../../docs/games/classics/GO-3-official-reference.json',import.meta.url)));
 let checked=0,legal=0,illegal=0,kos=0,exact=0;
 for(const f of corpus.positions){
  const board=Array(361).fill(0),fixed=Array(361).fill(false);
  f.rows.forEach((row,y)=>[...row].forEach((v,x)=>board[y*19+x]=v==='B'?1:v==='W'?2:0));
  for(const p of f.context)for(const q of group(board,p).stones)fixed[q]=true;
  const regions=new Set();
  for(const target of f.targets){
   const m=article7LocalModel(board,target.p,fixed,true);if(!m)continue;
   if(f.id==='18'&&[5,81,99].includes(target.p)){assert.equal(m.exactBoundary,true);assert.equal(article7LocalModel(board,target.p,fixed),null);exact++;}
   const key=m.reg.join(',');if(regions.has(key))continue;regions.add(key);
   const compare=(actual,bits)=>{
    for(const turn of [1,2])for(let i=0;i<m.reg.length;i++){
     const p=m.reg[i];let canonical;
     try{canonical=placement({board:actual,turn,ko:-1},p);if(canonical.removed.some(q=>fixed[q]))canonical=null}catch{canonical=null}
     const compact=m.move(bits,turn-1,i);checked++;
     assert.equal(!!compact,!!canonical,f.id+' legality '+p);
     if(!compact){illegal++;continue}
     legal++;if(canonical.ko>=0)kos++;
     const projected=actual.slice();for(let j=0;j<m.reg.length;j++)projected[m.reg[j]]=compact.b[0]&m.bits[j]?1:compact.b[1]&m.bits[j]?2:0;
     assert.deepEqual(projected,canonical.board,f.id+' board '+p);
     const removed=m.reg.filter((q,j)=>compact.removed&m.bits[j]);
     assert.deepEqual(removed,canonical.removed.slice().sort((a,b)=>a-b),f.id+' captures '+p);
     assert.equal(compact.ko?m.reg[m.bits.indexOf(compact.ko)]:-1,canonical.ko,f.id+' ko '+p);
    }
   };
   compare(board,m.start);
   // Every legal root placement is an independently checked successor.
   for(const turn of [1,2])for(let i=0;i<m.reg.length;i++){
    const a=m.move(m.start,turn-1,i);if(!a)continue;
    const b=placement({board,turn,ko:-1},m.reg[i]).board;compare(b,a.b);
   }
  }
 }
 assert.ok(checked>5000&&legal>0&&illegal>0&&kos>0);assert.equal(exact,3,'all previously excluded example 18 targets');
 console.log('Compact transition comparisons',checked,'legal',legal,'illegal',illegal,'ko',kos);
});

test('Article 7 best-first proof resolves long-life and disputed corner cases',async()=>{
 const corpus=JSON.parse(await readFile(new URL('../../../docs/games/classics/GO-3-official-reference.json',import.meta.url)));
 for(const [id,p,want] of [['6',1,'alive'],['24',1,'dead']]){
  const f=corpus.positions.find(x=>x.id===id),b=Array(361).fill(0),fixed=Array(361).fill(false);
  f.rows.forEach((row,y)=>[...row].forEach((v,x)=>b[y*19+x]=v==='B'?1:v==='W'?2:0));
  for(const p of f.context)for(const q of group(b,p).stones)fixed[q]=true;
  assert.equal(article7BestFirstProof(b,p,fixed),want,id);assert.equal(article7Proof(b,p,fixed),want,id);
 }
});

test('Article 7 triple-ko ban does not prohibit a later non-ko capture',()=>{
 const f=cases.find(x=>x.name.startsWith('official Article 7 example 8 triple-ko'));
 const before=replay(f,f.actions.slice(0,-1));
 assert.ok(before.confirmationBans[1].includes(95));
 const last=f.actions.at(-1),after=apply(before,last);
 assert.equal(after.confirmationBans[1].includes(95),false);
 assert.equal(after.confirmation[95],2);
 assert.deepEqual(after.board,before.board);
 assert.deepEqual(after.captures,before.captures);
 assert.equal(before.confirmation.filter((v,p)=>v===1&&after.confirmation[p]===0).length,8);
});

test('Article 7 extended closed-region proofs retain published ko and replacement verdicts',async()=>{
 const corpus=JSON.parse(await readFile(new URL('../../../docs/games/classics/GO-3-official-reference.json',import.meta.url)));
 for(const [id,p,want] of [['3',57,'alive'],['4',1,'alive'],['5',19,'alive'],['7-2B',0,'alive'],['8',58,'dead'],['8',116,'dead'],['12',0,'alive']]){
  const f=corpus.positions.find(x=>x.id===id),b=Array(361).fill(0),fixed=Array(361).fill(false);
  f.rows.forEach((row,y)=>[...row].forEach((v,x)=>b[y*19+x]=v==='B'?1:v==='W'?2:0));
  for(const p of f.context)for(const q of group(b,p).stones)fixed[q]=true;
  assert.equal(article7Proof(b,p,fixed),want,id+' '+p);
 }
});

test('Article 7 permanent occupation proves forced death without treating unresolved searches as verdicts',async()=>{
 const corpus=JSON.parse(await readFile(new URL('../../../docs/games/classics/GO-3-official-reference.json',import.meta.url)));
 const targets={'7-1':[4],'7-2A':[4],'8':[38],'14':[228,248],'22':[0,4,6]};
 for(const f of corpus.positions){
  if(!targets[f.id]&&f.id!=='1')continue;
  const b=Array(361).fill(0),fixed=Array(361).fill(false);
  f.rows.forEach((row,y)=>[...row].forEach((v,x)=>b[y*19+x]=v==='B'?1:v==='W'?2:0));
  for(const p of f.context)for(const q of group(b,p).stones)fixed[q]=true;
  if(f.id==='1'){for(const t of f.targets)assert.equal(article7PermanentOccupationProof(b,t.p,fixed),false,'living seki');continue}
  for(const p of targets[f.id]){
   assert.equal(article7PermanentOccupationProof(b,p,fixed),true,f.id+' '+p);
   assert.equal(article7Proof(b,p,fixed),'dead',f.id+' '+p);
   assert.equal(article7PermanentOccupationProof(b,p,Array(361).fill(false)),false,'open boundary');
  }
 }
});

test('Article 7 partitioned permanent occupation proves example 18 corner death',async()=>{
 const corpus=JSON.parse(await readFile(new URL('../../../docs/games/classics/GO-3-official-reference.json',import.meta.url)));
 const f=corpus.positions.find(x=>x.id==='18'),b=Array(361).fill(0),fixed=Array(361).fill(false);
 f.rows.forEach((row,y)=>[...row].forEach((v,x)=>b[y*19+x]=v==='B'?1:v==='W'?2:0));
 for(const p of f.context)for(const q of group(b,p).stones)fixed[q]=true;
 assert.equal(article7PermanentOccupationProof(b,3,fixed),true);
 assert.equal(article7Proof(b,3,fixed),'dead');
 for(const p of [1,19])assert.equal(article7PermanentOccupationProof(b,p,fixed),false);
 assert.equal(article7PermanentOccupationProof(b,3,Array(361).fill(false)),false);
});

test('Article 7 proved death must be marked before Article 8/10 score acceptance',()=>{
 const f=cases.find(x=>x.name==='Article 7 proved death and authoritative score acceptance');
 let s=replay(f,f.actions.slice(0,-3));
 assert.equal(s.phase,'scoring');
 assert.deepEqual(article7ScoringReview(s),[{point:0,status:'alive',conflict:false},{point:58,status:'dead',conflict:true}]);
 const before=canonical(s);
 for(const actor of [1,2])assert.throws(()=>apply(s,{type:'accept',actor}),/article 7 scoring contradiction/);
 assert.throws(()=>apply(s,{type:'seki',actor:1,point:58}));
 assert.throws(()=>apply(s,{type:'dead',actor:1,point:0}));
 assert.equal(canonical(s),before);
 s=apply(s,f.actions.at(-3));
 assert.deepEqual(article7ScoringReview(s).map(x=>x.conflict),[false,false]);
 assert.deepEqual(classifyTerritory(s).removed,[58]);
 assert.deepEqual(classifyTerritory(s).scores,[682,13]);
 s=apply(s,f.actions.at(-2));assert.deepEqual(s.accepted,[true,false]);
 // A spurious seki proposal may be toggled, but never finalized or
 // allowed to erase territory or make a proved dead stone nonremovable.
 const falseSeki=apply(s,{type:'seki',actor:2,point:0});
 assert.deepEqual(falseSeki.accepted,[false,false]);
 assert.deepEqual(classifyTerritory(falseSeki),classifyTerritory(s));
 assert.equal(article7ScoringReview(falseSeki).find(x=>x.point===0).conflict,true);
 for(const actor of [1,2])assert.throws(()=>apply(falseSeki,{type:'accept',actor}),/article 7 scoring contradiction/);
 const restored=apply(falseSeki,{type:'seki',actor:1,point:0});
 assert.deepEqual(article7ScoringReview(restored).map(x=>x.conflict),[false,false]);
 assert.deepEqual(restored.accepted,[false,false]);
 const unmarked=apply(s,{type:'dead',actor:2,point:58});
 assert.deepEqual(unmarked.accepted,[false,false]);
 assert.throws(()=>apply(unmarked,{type:'accept',actor:2}));
 s=apply(s,f.actions.at(-1));assert.equal(s.phase,'finished');
 assert.deepEqual(s.scores,[682,13]);assert.equal(s.board[58],2);assert.deepEqual(s.captures,[0,0]);
});

test('Article 7 strict replacement proof closes recursive double-ko obligations',async()=>{
 const corpus=JSON.parse(await readFile(new URL('../../../docs/games/classics/GO-3-official-reference.json',import.meta.url)));
 for(const [id,p,want] of [['25',3,'dead'],['6',1,'alive'],['25',1,'alive'],['25',4,'alive']]){
  const f=corpus.positions.find(x=>x.id===id),b=Array(361).fill(0),fixed=Array(361).fill(false);
  f.rows.forEach((row,y)=>[...row].forEach((v,x)=>b[y*19+x]=v==='B'?1:v==='W'?2:0));
  for(const p of f.context)for(const q of group(b,p).stones)fixed[q]=true;
  assert.equal(article7BestFirstProof(b,p,fixed,true),want,id+' '+p);
  if(want==='dead')assert.equal(article7BestFirstProof(b,p,fixed,true,0),'unknown','open recursive continuation');
  assert.equal(article7Proof(b,p,fixed),want,id+' '+p+' integrated');
  assert.equal(article7BestFirstProof(b,p,Array(361).fill(false),true),'unknown','open boundary');
 }
});

test('Article 7 occupation continuation uses exact board and bounded work',async()=>{
 const corpus=JSON.parse(await readFile(new URL('../../../docs/games/classics/GO-3-official-reference.json',import.meta.url)));
 const f=corpus.positions.find(x=>x.id==='6'),b=Array(361).fill(0),fixed=Array(361).fill(false);
 f.rows.forEach((row,y)=>[...row].forEach((v,x)=>b[y*19+x]=v==='B'?1:v==='W'?2:0));
 for(const p of f.context)for(const q of group(b,p).stones)fixed[q]=true;
 const m=article7LocalModel(b,6,fixed);
 // Exact compact boards reached in the long-life recursive search:
 // no black stones remain; white must prevent any surviving invasion.
 const shared={work:0,limit:300000,good:new Set()};
 assert.equal(article7OccupationFrom(m,[0n,0x1c87n],0,[0n,0n],shared),true);
 assert.equal(article7OccupationFrom(m,[0n,0x4e0n],0,[0n,0n],shared),true);
 assert.ok(shared.work<=shared.limit);
 assert.equal(article7OccupationFrom(m,[0n,0x1c87n],0,[0n,0n],{work:0,limit:0,good:new Set()}),false);
 assert.equal(article7OccupationFrom(null,[0n,0n],0,[0n,0n]),false);
});

// Conditional Article 8/10 examples: real seki annotations do not alter
// territory, and false seki annotations cannot suppress valid territory.
test('Article 8 seki annotations cannot override derived classification',async()=>{
 const corpus=JSON.parse(await readFile(new URL('../../../docs/games/classics/GO-3-official-scoring.json',import.meta.url)));
 for(const f of corpus.positions){const s=structuredClone(create());f.rows.forEach((r,y)=>[...r].forEach((v,x)=>s.board[y*19+x]=v==='B'?1:v==='W'?2:0));s.dead=f.dead.slice();const base=classifyTerritory(s);
  for(const p of [0,1,2,3,4,5,19,20,21,22,23,38,39,40,41,42,57,58]){if(!s.board[p]||s.dead.includes(p))continue;s.seki=group(s.board,p).stones;assert.deepEqual(classifyTerritory(s),base,f.id+' '+p);}
 }
});

test('Article 7 independent exterior support resolves dependent seki without board mutation',async()=>{
 const corpus=JSON.parse(await readFile(new URL('../../../docs/games/classics/GO-3-official-reference.json',import.meta.url)));
 for(const f of corpus.positions){const b=Array(361).fill(0),fixed=Array(361).fill(false);
  f.rows.forEach((row,y)=>[...row].forEach((v,x)=>b[y*19+x]=v==='B'?1:v==='W'?2:0));
  for(const p of f.context)for(const q of group(b,p).stones)fixed[q]=true;
  const before=JSON.stringify([b,fixed]);
  for(const t of f.targets){const expected=f.id==='18'&&[5,81,99].includes(t.p);
   assert.equal(article7SekiCollapseProof(b,t.p,fixed),expected,f.id+' '+t.p);
   if(expected){assert.equal(t.status,'dead');assert.equal(article7Proof(b,t.p,fixed),'dead');assert.equal(article7SekiCollapseProof(b,t.p,Array(361).fill(false)),false)}
   assert.equal(JSON.stringify([b,fixed]),before);
  }
 }
});

// The strict graph must reuse only independently closed certificates.
test('Article 7 exact proof graph reuses closed cycles and retains open replacement obligations',async()=>{
 const corpus=JSON.parse(await readFile(new URL('../../../docs/games/classics/GO-3-official-reference.json',import.meta.url)));
 for(const [id,p,want,limit] of [['6',1,'alive',20160],['11B',7,'alive',18796],['25',3,'dead',80832]]){
  const f=corpus.positions.find(x=>x.id===id),b=Array(361).fill(0),fixed=Array(361).fill(false);
  f.rows.forEach((row,y)=>[...row].forEach((v,x)=>b[y*19+x]=v==='B'?1:v==='W'?2:0));for(const p of f.context)for(const q of group(b,p).stones)fixed[q]=true;
  const stats={};assert.equal(article7BestFirstProof(b,p,fixed,true,1024,stats),want);assert.ok(stats.reused>0&&stats.closedCycles>0&&stats.nodes<limit);
  if(id==='25'){assert.ok(stats.deferred>0);assert.equal(article7BestFirstProof(b,p,fixed,true,0),'unknown')}
 }
});
