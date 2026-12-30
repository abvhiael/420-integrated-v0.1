import {readFile,writeFile} from 'node:fs/promises';
import {createHash} from 'node:crypto';
import {fileURLToPath} from 'node:url';
import {join,dirname} from 'node:path';
import assert from 'node:assert/strict';
const dir=dirname(fileURLToPath(import.meta.url));
const index=JSON.parse(await readFile(join(dir,'transfer-index.json'),'utf8'));
const gitBlob=b=>createHash('sha1').update('blob '+b.length+'\0').update(b).digest('hex');
const sha256=b=>createHash('sha256').update(b).digest('hex');
const chunks=[];
for(const [i,part] of index.parts.entries()){
 assert.equal(part.part,index.archive+'.part-'+String(i+1).padStart(3,'0'));
 const b=await readFile(join(dir,'parts',part.part));
 assert.equal(b.length,part.bytes);assert.equal(sha256(b),part.sha256);assert.equal(gitBlob(b),part.blob);chunks.push(b);
}
const full=Buffer.concat(chunks);
assert.equal(full.length,index.bytes);assert.equal(sha256(full),index.sha256);assert.equal(gitBlob(full),index.git_blob_sha1);
const destination=process.argv[2];if(destination)await writeFile(destination,full);
console.log(JSON.stringify({parts:chunks.length,bytes:full.length,sha256:index.sha256,verified:true,destination:destination||null}));
