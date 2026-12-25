import {readFileSync,writeFileSync,mkdirSync,copyFileSync,statSync,existsSync,readdirSync} from 'node:fs';
import {resolve,dirname,join} from 'node:path';
import {fileURLToPath} from 'node:url';
import {createHash} from 'node:crypto';
import {loadFoundationPolicy} from '../web/core/policy.mjs';
const root=resolve(dirname(fileURLToPath(import.meta.url)),'..'),web=join(root,'web');
const out=resolve(process.argv[2]||'shutterbud-dist');
if(existsSync(out)&&readdirSync(out).length)throw Error('Build directory must be empty');
const m=JSON.parse(readFileSync(join(root,'manifest.json'),'utf8'));loadFoundationPolicy(m);
const a=JSON.parse(readFileSync(join(web,'asset-manifest.json'),'utf8'));const hash=b=>createHash('sha256').update(b).digest('hex');
let total=0;const assets=[];
if(JSON.stringify(readdirSync(join(web,'assets')).sort())!==JSON.stringify(a.assets.map(x=>x.file).sort()))throw Error('Asset inventory mismatch');
for(const spec of a.assets){if(!/^[a-z0-9-]+\.(svg|webp|png)$/.test(spec.file))throw Error('Asset path');const bytes=readFileSync(join(web,'assets',spec.file));const digest=hash(bytes);if(bytes.length!==spec.bytes||bytes.length>a.budget.maxAssetBytes||(spec.sha256&&spec.sha256!==digest))throw Error('Asset integrity: '+spec.file);if(spec.file.endsWith('.webp')){if(bytes.toString('ascii',0,4)!=='RIFF'||bytes.toString('ascii',8,16)!=='WEBPVP8X'||bytes.readUIntLE(24,3)+1!==spec.width||bytes.readUIntLE(27,3)+1!==spec.height||!(bytes[20]&16))throw Error('Logo dimensions/alpha');}else if(spec.file.endsWith('.png')){if(!spec.sha256||bytes.length<45||!bytes.subarray(0,8).equals(Buffer.from([137,80,78,71,13,10,26,10]))||bytes.readUInt32BE(8)!==13||bytes.toString('ascii',12,16)!=='IHDR'||bytes.readUInt32BE(16)!==spec.width||bytes.readUInt32BE(20)!==spec.height||bytes[24]!==8||![2,6].includes(bytes[25])||bytes[26]!==0||bytes[27]!==0||![0,1].includes(bytes[28])||!bytes.subarray(-12).equals(Buffer.from([0,0,0,0,73,69,78,68,174,66,96,130])))throw Error('PNG format/dimensions: '+spec.file);}else{const s=bytes.toString('utf8');if(!s.includes('width="'+spec.width+'" height="'+spec.height+'"')||/<script|foreignObject|onload=|href=|<!DOCTYPE/i.test(s))throw Error('SVG dimensions/safety');}total+=bytes.length;assets.push({...spec,sha256:digest});}
if(total>a.budget.totalBytes)throw Error('Asset budget');
const list=['index.html','styles.css','app.mjs','core/policy.mjs','_headers',...assets.map(x=>'assets/'+x.file)];
for(const p of list){mkdirSync(dirname(join(out,p)),{recursive:true});copyFileSync(join(web,p),join(out,p));}
writeFileSync(join(out,'runtime-config.mjs'),'export default '+JSON.stringify(m)+';\n');
writeFileSync(join(out,'asset-manifest.json'),JSON.stringify({...a,assets},null,2)+'\n');
const files=[...list,'runtime-config.mjs','asset-manifest.json'].sort();let publication=0;const sums=files.map(p=>{const b=readFileSync(join(out,p));publication+=b.length;return hash(b)+'  '+p;}).join('\n')+'\n';if(publication>a.budget.publicationBytes)throw Error('Publication budget');writeFileSync(join(out,'SHA256SUMS'),sums);
console.log(JSON.stringify({assets:assets.length,assetBytes:total,publicationBytes:publication,files:files.length,sourceSha256:a.source.sha256}));
