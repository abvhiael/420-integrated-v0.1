import {readFile,writeFile} from 'node:fs/promises';
import {createHash} from 'node:crypto';
import {fileURLToPath} from 'node:url';
import {join,dirname} from 'node:path';
import assert from 'node:assert/strict';
const dir=dirname(fileURLToPath(import.meta.url));
const index=JSON.parse(await readFile(join(dir,'transfer-index.json'),'utf8'));
const chunks=[];for(const [i,part] of index.parts.entries()){assert.equal(part.part,index.archive+'.part-'+String(i+1).padStart(3,'0'));const b=await readFile(join(dir,'parts',part.part));assert.equal(b.length,part.bytes);assert.equal(createHash('sha256').update(b).digest('hex'),part.sha256);assert.equal(createHash('sha1').update('blob '+b.length+'\\0'.replace('\\0','\0')).update(b).digest('hex'),part.blob);chunks.push(b)}
const full=Buffer.concat(chunks);assert.equal(full.length,index.bytes);assert.equal(createHash('sha256').update(full).digest('hex'),index.sha256);assert.equal(createHash('sha1').update('blob '+full.length+'\\0'.replace('\\0','\0')).update(full).digest('hex'),index.git_blob_sha1);const destination=process.argv[2];if(destination)await writeFile(destination,full);console.log(JSON.stringify({parts:chunks.length,bytes:full.length,sha256:index.sha256,verified:true,destination:destination||null}));
