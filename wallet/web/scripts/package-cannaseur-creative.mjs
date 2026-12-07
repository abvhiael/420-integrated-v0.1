import {createHash} from 'node:crypto';
import {open, mkdir, writeFile} from 'node:fs/promises';
import {join} from 'node:path';
import {MAX_CREATIVE_BYTES,validateCreativePng} from '../core/cannaseur-png.js';

const [source,output]=process.argv.slice(2);
if (!source || !output) throw new Error('Usage: node package-cannaseur-creative.mjs <source.png> <publish-root>');
const file=await open(source,'r');
let data;
try {
  const {size}=await file.stat();
  if (size > MAX_CREATIVE_BYTES) throw new Error('Creative exceeds the byte limit');
  const buffer=Buffer.alloc(MAX_CREATIVE_BYTES+1);
  let length=0;
  while (length < buffer.length) {
    const {bytesRead}=await file.read(buffer,length,buffer.length-length,null);
    if (!bytesRead) break;
    length+=bytesRead;
  }
  data=buffer.subarray(0,length);
} finally {
  await file.close();
}
validateCreativePng(data);
const hash=createHash('sha256').update(data).digest('hex');
const directory=join(output,'cannaseur-media');
await mkdir(directory,{recursive:true});
const path=join(directory,hash+'.png');
await writeFile(path,data,{flag:'wx'});
process.stdout.write(JSON.stringify({metadataHash:'0x'+hash,path})+'\n');
