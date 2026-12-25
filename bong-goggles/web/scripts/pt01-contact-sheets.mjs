import {mkdir,readFile,writeFile} from 'node:fs/promises';
import {resolve} from 'node:path';
import {createHash} from 'node:crypto';
import assert from 'node:assert/strict';
import sharp from 'sharp';
import {manifest} from './potopoly-art-publish.mjs';
const out=resolve(process.argv[2]||'');
assert.ok(process.argv[2],'Specify evidence directory');
await mkdir(out,{recursive:true});
const source=resolve(import.meta.dirname,'..',manifest.root);
const groups=[
 ['board-logo-wallpaper',n=>!n.includes('/')],
 ['tokens',n=>n.startsWith('tokens/')],
 ['good-karma',n=>n.startsWith('cards/good-karma/')],
 ['high-risk',n=>n.startsWith('cards/high-risk/')],
 ['deeds',n=>n.startsWith('cards/property-deeds/')],
 ['currency-buildings',n=>n.startsWith('currency/')||n.startsWith('buildings/')],
 ['characters-markers-dice',n=>/^(characters|markers|dice)\//.test(n)],
 ['ui',n=>n.startsWith('ui/')]
];
const names=Object.keys(manifest.assets);
const used=new Set();
for(const [id,select] of groups){
 const group=names.filter(select).sort();
 for(let offset=0;offset<group.length;offset+=24){
  const batch=group.slice(offset,offset+24),cols=Math.min(4,batch.length),cw=320,ch=285,rows=Math.ceil(batch.length/cols);
  const layers=[];
  for(const [i,name] of batch.entries()){
   assert.ok(!used.has(name));used.add(name);
   const data=await readFile(resolve(source,name)),pin=manifest.assets[name];
   assert.equal(createHash('sha1').update('blob '+data.length+'\0').update(data).digest('hex'),pin.blob);
   const x=i%cols*cw,y=Math.floor(i/cols)*ch;
   const thumb=await sharp(data).resize(cw-16,ch-50,{fit:'contain',background:'#eeeeee'}).flatten({background:'#eeeeee'}).png().toBuffer();
   layers.push({input:thumb,left:x+8,top:y+8});
   const filename=name.split('/').at(-1).replace(/\.png$/,'');
   const chunks=filename.match(/.{1,35}(?:-|$)|.{1,35}/g)||[filename];
   const escaped=chunks.slice(0,3).map(s=>s.replace(/&/g,'&amp;').replace(/</g,'&lt;'));
   const svg=Buffer.from('<svg width="'+cw+'" height="42"><rect width="100%" height="100%" fill="#fff"/>'+escaped.map((s,j)=>'<text x="8" y="'+(13+j*12)+'" font-size="11" font-family="sans-serif" fill="#222">'+s+'</text>').join('')+'</svg>');
   layers.push({input:svg,left:x,top:y+ch-42});
  }
  await sharp({create:{width:cols*cw,height:rows*ch,channels:3,background:'#fff'}}).composite(layers).jpeg({quality:86}).toFile(resolve(out,id+'-'+String(offset/24+1).padStart(2,'0')+'.jpg'));
 }
}
assert.equal(used.size,names.length,'Contact sheet coverage');
await writeFile(resolve(out,'CONTACT-SHEETS.json'),JSON.stringify({sourceAssets:names.length,covered:used.size,groups:groups.map(([n])=>n)},null,2)+'\n');
