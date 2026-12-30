import {mkdir,copyFile,readFile,writeFile,stat} from 'node:fs/promises';
import {resolve,dirname,relative,isAbsolute,sep} from 'node:path';
import {fileURLToPath} from 'node:url';
import {createHash} from 'node:crypto';
import assert from 'node:assert/strict';
const root=fileURLToPath(new URL('../../..',import.meta.url)),pkg=resolve(root,'packages/forty-fives'),web=resolve(root,'bong-goggles/web');
const hash=(b,algorithm='sha256')=>createHash(algorithm).update(b).digest('hex');
export async function buildRestrictedFortyFives(out,{env=process.env}={}){
 out=resolve(out);const rel=relative(root,out);
 if(env.FF_INTERNAL_TABLETOP!=='1'||env.CF_PAGES==='1'||env.NODE_ENV==='production'||(!rel.startsWith('..'+sep)&&!isAbsolute(rel)))throw Error('FF-06 candidate must remain outside production and repository output');
 try{await stat(out);throw Error('Output already exists');}catch(e){if(e.code!=='ENOENT')throw e;}
 const records=[];
 async function copy(source,destination){
  const b=await readFile(source),dest=resolve(out,destination);await mkdir(dirname(dest),{recursive:true});await writeFile(dest,b);records.push({path:destination,bytes:b.length,sha256:hash(b)});
 }
 const prefix='assets/games/45s',manifest=JSON.parse(await readFile(resolve(web,prefix,'asset-manifest.json'),'utf8'));
 const approved=manifest.assets.filter(a=>a.role==='runtime');
 assert.equal(approved.length,453);
 for(const a of approved){
  const source=resolve(web,prefix,a.path),b=await readFile(source);
  assert.equal(b.length,a.bytes,a.path);assert.equal(hash(Buffer.concat([Buffer.from('blob '+b.length+'\0'),b]),'sha1'),a.blob,a.path);
  if(a.sha256)assert.equal(hash(b),a.sha256,a.path);
  await copy(source,prefix+'/'+a.path);
 }
 for(const n of ['engine.mjs','profile.mjs','bot.mjs','bot-observation.mjs','bot-policy.mjs','trick-bot-tools.mjs'])await copy(resolve(pkg,n),'games/45s/'+n);
 for(const n of ['index.html','table.css','entry.mjs','controller.mjs','persistence.mjs'])await copy(resolve(pkg,'tabletop',n),'games/45s/play/'+n);
 await copy(resolve(web,'core/forty-fives-art.js'),'games/45s/play/art.mjs');
 const result={restricted:true,publicActivation:false,entry:'games/45s/play/index.html',assets:approved.length,files:records};
 await writeFile(resolve(out,'ff06-manifest.json'),JSON.stringify(result,null,2)+'\n');return result;
}
