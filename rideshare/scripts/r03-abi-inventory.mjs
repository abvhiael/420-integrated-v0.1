import {readFileSync,writeFileSync} from 'node:fs';
import {join} from 'node:path';
import {keccak256Hex} from '../../wallet/web/core/keccak.js';
const manifest=JSON.parse(readFileSync(new URL('../../docs/rideshare/LIFTD-R03-CONTRACT-INVENTORY.json',import.meta.url)));
const [outputDir,outputFile]=process.argv.slice(2);
const hash=s=>keccak256Hex(new TextEncoder().encode(s));
const type=p=>p.type.startsWith('tuple')?'('+p.components.map(type).join(',')+')'+p.type.slice(5):p.type;
const owners=manifest.owners.map(owner=>{
 const art=JSON.parse(readFileSync(join(outputDir,owner.path.split('/').at(-1),owner.name+'.json')));
 if(!Array.isArray(art.abi))throw Error('ABI missing '+owner.name);
 for(const [kind,required] of [['function',owner.functions],['event',owner.events]])for(const name of required)
  if(!art.abi.some(x=>x.type===kind&&x.name===name))throw Error(owner.name+' missing '+kind+' '+name);
 const entries=art.abi.filter(x=>['function','event','error'].includes(x.type)).map(x=>{
  const signature=x.name+'('+x.inputs.map(type).join(',')+')', digest=hash(signature);
  return {...x,signature,...(x.type==='event'?{topic0:digest}:{selector:digest.slice(0,10)})};
 });
 return {...owner,abi:entries};
});
const ids=manifest.identifierLibraries.map(x=>({...x,constants:x.constants.map(k=>({...k,identifier:hash(k.preimage)}))}));
writeFileSync(outputFile,JSON.stringify({ownerBaseline:manifest.ownerBaseline,owners,identifierLibraries:ids},null,2)+'\n');
console.log('Compiled ABI inventory:',owners.length,'owners;',owners.reduce((n,x)=>n+x.abi.length,0),'function/event/error entries;',ids.reduce((n,x)=>n+x.constants.length,0),'identifiers');
