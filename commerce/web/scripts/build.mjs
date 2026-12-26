import {build} from 'esbuild';
import {readFileSync,mkdirSync,copyFileSync,writeFileSync,rmSync } from 'node:fs';
import {resolve,basename} from 'node:path';
import {createHash} from 'node:crypto';
import {validateConfig} from '../core/wallet.js';
let config=null;
if(process.env.COMMERCE_WEB_MANIFEST){const bytes=readFileSync(process.env.COMMERCE_WEB_MANIFEST);if(!/^[a-f0-9]{64}$/.test(process.env.COMMERCE_WEB_MANIFEST_SHA256??'')||createHash('sha256').update(bytes).digest('hex')!==process.env.COMMERCE_WEB_MANIFEST_SHA256)throw new Error('Approved manifest SHA256 required');config=validateConfig(JSON.parse(bytes));}
const output=process.env.COMMERCE_WEB_TEST_OUTPUT?resolve(process.env.COMMERCE_WEB_TEST_OUTPUT):new URL('../dist',import.meta.url).pathname;
if(process.env.COMMERCE_WEB_TEST_OUTPUT&&(!/com4-browser-[^/]+\/site$/.test(output)||basename(output)!=='site'))throw new Error('Invalid isolated browser-test output');
rmSync(output,{recursive:true,force:true});mkdirSync(output,{recursive:true});
await build({entryPoints:[new URL('../app.js',import.meta.url).pathname,new URL('../public.js',import.meta.url).pathname,new URL('../operations.js',import.meta.url).pathname],bundle:true,format:'esm',target:'es2022',outdir:output,define:{COMMERCE_CONFIG:JSON.stringify(config)}});
// Preserve source entrypoints for development while publishing the public market at /.
for(const file of ['style.css','public.css','high_street_logo.png'])copyFileSync(new URL('../'+file,import.meta.url),resolve(output,file));
const routeLinks=html=>html.replaceAll('href="public.html"','href="/"').replaceAll('href="index.html"','href="builder.html"');
for(const [source,destination] of [['public.html','index.html'],['public.html','public.html'],['index.html','builder.html'],['operations.html','operations.html']])writeFileSync(resolve(output,destination),routeLinks(readFileSync(new URL('../'+source,import.meta.url),'utf8')));

// Publish the isolated showcase; approved manifest builds keep the canonical root.
const showcaseSource=new URL('../showcase/',import.meta.url);
mkdirSync(resolve(output,'showcase'),{recursive:true});
for(const file of ['catalog.js','showcase.js','showcase.css'])copyFileSync(new URL(file,showcaseSource),resolve(output,'showcase',file));
const inventory=JSON.parse(readFileSync(new URL('assets/manifest.json',showcaseSource),'utf8'));
const published=[inventory.hero,...inventory.products.map(p=>p.path),...inventory.merchants.map(m=>m.path),...inventory.ui];
if(new Set(published).size!==published.length||inventory.products.length!==72||inventory.merchants.length!==12)throw new Error('Invalid showcase inventory');
for(const file of published){
  if(!/^assets\/(?:products\/|merchants\/|ui\/)?[a-z0-9-]+\.png$/.test(file))throw new Error('Invalid showcase path '+file);
  const bytes=readFileSync(new URL(file,showcaseSource));
  if(bytes.subarray(0,8).toString('hex')!=='89504e470d0a1a0a')throw new Error('Invalid showcase PNG '+file);
  mkdirSync(resolve(output,'showcase',file,'..'),{recursive:true});
  writeFileSync(resolve(output,'showcase',file),bytes);
}
writeFileSync(resolve(output,'showcase/assets/manifest.json'),JSON.stringify(inventory));
const showcaseHTML=readFileSync(new URL('index.html',showcaseSource),'utf8');
writeFileSync(resolve(output,'demo.html'),showcaseHTML);
if(!config)writeFileSync(resolve(output,'index.html'),showcaseHTML);
writeFileSync(resolve(output,'_headers'),`/*\n  Content-Security-Policy: default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' blob:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'\n  X-Content-Type-Options: nosniff\n  Referrer-Policy: no-referrer\n  Permissions-Policy: camera=(), microphone=(), geolocation=()\n  Cache-Control: no-store\n`);
console.log('Commerce static builder built; approved deployment configuration '+(config?'pinned':'absent — signing disabled'));
