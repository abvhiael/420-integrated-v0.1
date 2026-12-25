import {mkdtemp,rm,writeFile} from 'node:fs/promises';
import {resolve,join} from 'node:path';
import {tmpdir} from 'node:os';
import {publishPotopolyArt,verifyPublishedPotopolyArt} from './potopoly-art-publish.mjs';
const root=resolve(import.meta.dirname,'..');
const external=process.argv[2]==='--dist';
const out=external?resolve(root,'dist'):await mkdtemp(join(tmpdir(),'pt01-'));
try{
 if(!external)await publishPotopolyArt(root,out);
 const result=await verifyPublishedPotopolyArt(root,out);
 const record={phase:'PT-01',...result,mode:external?'existing-build':'isolated-publication',status:'PASS'};
 if(process.env.PT01_EVIDENCE)await writeFile(process.env.PT01_EVIDENCE,JSON.stringify(record,null,2)+'\n');
 console.log(JSON.stringify({phase:record.phase,mode:record.mode,count:record.count,bytes:record.total,status:record.status}));
}finally{if(!external)await rm(out,{recursive:true,force:true});}
