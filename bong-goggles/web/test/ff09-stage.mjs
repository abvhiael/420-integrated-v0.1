import assert from 'node:assert/strict';
import {mkdir,cp,readFile,writeFile,rm} from 'node:fs/promises';
import {resolve,dirname} from 'node:path';
import {createHash} from 'node:crypto';
import {publishFortyFivesLocal} from '../scripts/forty-fives-local-publish.mjs';
import {publishFF09Restricted} from '../scripts/forty-fives-restricted-publish.mjs';
const web=resolve(import.meta.dirname,'..'),out=resolve(process.env.FF09_WEB_ROOT);
await mkdir(out,{recursive:true});await cp(resolve(web,'core'),resolve(out,'core'),{recursive:true});
const manifest=JSON.parse(await readFile(resolve(web,'assets/games/45s/asset-manifest.json'),'utf8')),assets=manifest.assets.filter(x=>x.role==='runtime');assert.equal(assets.length,453);
for(const a of assets){const rel='assets/games/45s/'+a.path,b=await readFile(resolve(web,rel));assert.equal(createHash('sha1').update('blob '+b.length+'\0').update(b).digest('hex'),a.blob);const dest=resolve(out,rel);await mkdir(dirname(dest),{recursive:true});await writeFile(dest,b)}
const env={BG_FF09_RESTRICTED:'1',BG_FORTY_FIVES_ACTIVATION:'restricted-local'};
await assert.rejects(publishFF09Restricted(web,out,{env:{}}));await assert.rejects(publishFF09Restricted(web,out,{env:{...env,CF_PAGES:'1'}}));
await publishFortyFivesLocal(web,out,{env,production:false});assert.equal(await readFile(resolve(out,'games/45s/online/index.html'),'utf8'),await readFile(resolve(web,'scripts/forty-fives-online-locked.html'),'utf8'));
await publishFF09Restricted(web,out,{env});assert.match(await readFile(resolve(out,'core/forty-fives-online-entry.js'),'utf8'),/enabled:true/);assert.match(await readFile(resolve(out,'games/45s/play/index.html'),'utf8'),/Online multiplayer/);
console.log('FF09_STAGED 453 byte-verified artwork assets, default locked route and explicit restricted overlay');
