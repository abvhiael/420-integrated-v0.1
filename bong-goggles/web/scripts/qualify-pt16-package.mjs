import assert from 'node:assert/strict';
import {readFile,writeFile,readdir} from 'node:fs/promises';
import {resolve} from 'node:path';
import {createHash} from 'node:crypto';
import {verifyPublishedPotopolyArt} from './potopoly-art-publish.mjs';
const root=resolve(import.meta.dirname,'..'),dist=resolve(root,'dist'),evidence=resolve(root,'../../qualification/pt16-live');
const previous=JSON.parse(await readFile(resolve(evidence,'previous-runtime.json')));
assert.deepEqual(JSON.parse(await readFile(resolve(dist,'runtime-config.json'))),previous,'Preserve exact canonical runtime config');
const art=await verifyPublishedPotopolyArt(root,dist);assert.equal(art.count,181);
const sha=b=>createHash('sha256').update(b).digest('hex');
const runtime=[];
for(const name of (await readdir(resolve(root,'core'))).filter(n=>n.startsWith('potopoly-'))){
 const p='core/'+name,bytes=await readFile(resolve(dist,p));assert.deepEqual(bytes,await readFile(resolve(root,p)),p);runtime.push({path:p,sha256:sha(bytes),bytes:bytes.length});
}
for(const [p,source] of [['games/potopoly/index.html','core/potopoly-table.html'],['games/potopoly/table/index.html','core/potopoly-table.html'],['games/potopoly/online/index.html','core/potopoly-online.html'],['core/games-ui.js','core/games-ui.js'],['core/classics.js','core/classics.js']]){
 const bytes=await readFile(resolve(dist,p));assert.deepEqual(bytes,await readFile(resolve(root,source)),p);runtime.push({path:p,sha256:sha(bytes),bytes:bytes.length});
}
await writeFile(resolve(evidence,'PACKAGE.json'),JSON.stringify({status:'PASS',artwork:art.count,bytes:art.total,assets:art.inventory.filter(x=>x.runtime).map(x=>({name:x.name,sha256:x.sha256,bytes:x.bytes})),runtime},null,2)+'\n');
console.log('PT16 package PASS',art.count,'artwork',runtime.length,'runtime paths');
