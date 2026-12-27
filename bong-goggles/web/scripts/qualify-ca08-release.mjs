import assert from 'node:assert/strict';
import {readFile,readdir,stat,writeFile} from 'node:fs/promises';
import {resolve,dirname,relative,extname} from 'node:path';
import {createHash} from 'node:crypto';
import {caArtPaths,caPrintPath} from './canasta-art-publish.mjs';
import {canastaDeck} from '../core/canasta-rules.js';
import {ART,AVATARS,cardArt} from '../core/canasta-local.js';
const root=resolve('dist'),src=resolve('.'),result=resolve(process.argv[2]);
const sha=b=>createHash('sha256').update(b).digest('hex');
const visited=new Set(),assets=new Set();
const read=async p=>{assert.ok(p.startsWith(root+'/'),p);const b=await readFile(p);assert.ok(b.length>0,p);return b};
async function ref(p){let name=p.split(/[?#]/)[0];if(!name||!name.startsWith('/'))return;const abs=resolve(root,'.'+name);if(name.startsWith('/assets/games/canasta/')){assert.ok(caArtPaths.has(name.slice(1)),name);await read(abs);assets.add(name.slice(1))}else if(name.startsWith('/core/'))await walk(abs)}
async function walk(p){if(visited.has(p))return;visited.add(p);const b=await read(p),s=b.toString('utf8'),rel=relative(root,p);assert.ok(!/(?:BEGIN (?:RSA |EC |OPENSSH )?PRIVATE KEY|postgres(?:ql)?:\/\/[^\s"'<>]+:[^\s"'<>]+@|CA0[4-8]_(?:COOKIE|TEST_DSN|CHILD_KEY)|ACCOUNT420_TEST_DSN)/i.test(s),rel);
 if(rel.startsWith('core/canasta-'))assert.deepEqual(b,await readFile(resolve(src,rel)),rel);
 if(extname(p)==='.js'){for(const m of s.matchAll(/(?:^|\n)\s*(?:import|export)\s+(?:[^\n;]*?\sfrom\s*)?['"]([^'"]+)['"]/g)){assert.ok(m[1].startsWith('.'),rel+' nonrelative dependency '+m[1]);await walk(resolve(dirname(p),m[1]))}}
 if(extname(p)==='.html'){for(const m of s.matchAll(/(?:src|href)="(\/[^"]+)"/g))await ref(m[1]);assert.ok(s.includes("default-src 'self'")&&s.includes("object-src 'none'"),rel)}
 if(extname(p)==='.css'){for(const m of s.matchAll(/url\(\s*['"]?(\/[^)'"]+)['"]?\s*\)/g))await ref(m[1])}
}
for(const f of ['canasta-table.html','canasta-online.html'])await walk(resolve(root,'core',f));
for(const f of await readdir(resolve(src,'core')))if(/^canasta-.*\.(js|css|html)$/.test(f))await walk(resolve(root,'core',f));
for(const card of canastaDeck())await ref(cardArt(card.id));
for(const a of AVATARS)await ref(ART+'avatars/'+a);
for(const name of caArtPaths){await read(resolve(root,name));assets.add(name)}
await read(resolve(root,caPrintPath));
const lock=JSON.parse(await readFile('package-lock.json','utf8')),pkg=JSON.parse(await readFile('package.json','utf8'));
assert.equal(pkg.dependencies.sharp,'0.35.6');assert.equal(lock.packages['node_modules/sharp'].version,pkg.dependencies.sharp);
for(const [name,v] of Object.entries(lock.packages)){if(!name)continue;assert.ok(v.version&&v.integrity&&!v.link,name)}
async function inventory(dir){for(const e of await readdir(dir,{withFileTypes:true})){const p=resolve(dir,e.name),rel=relative(root,p);assert.ok(!/(^|\/)(qualification|testdata|fixtures|\.git)(\/|$)|(?:\.test\.[cm]?js|\.env|\.pem|\.key|\.jsonl\.gz)$/i.test(rel),rel);if(e.isDirectory())await inventory(p);else assert.ok(e.isFile(),rel)}}
await inventory(root);
const files=[...visited].sort();let codeBytes=0;for(const p of files)codeBytes+=(await stat(p)).size;
let artBytes=0;for(const p of assets)artBytes+=(await stat(resolve(root,p))).size;
assert.ok(artBytes<=16*1024*1024);assert.ok(codeBytes<=240*1024);
const report={runtimeModules:files.map(p=>relative(root,p)),moduleHashes:Object.fromEntries(await Promise.all(files.map(async p=>[relative(root,p),sha(await read(p))]))),assets:assets.size,artBytes,artBudget:16*1024*1024,codeBytes,codeBudget:240*1024,lockfileSha256:sha(await readFile('package-lock.json')),privateFixturesPublished:false};
await writeFile(result,JSON.stringify(report,null,2)+'\n');console.log('CA08 RELEASE INTEGRITY PASS',JSON.stringify({modules:files.length,assets:assets.size,artBytes,codeBytes}));
