import assert from 'node:assert/strict';
import {createHash} from 'node:crypto';
import {readFile} from 'node:fs/promises';
import {resolve} from 'node:path';
import {chromium} from 'playwright';
import {HR_ART,HR_PREFIX} from '../core/hearts-art.js';
const origin='https://bonggoggles.420integrated.org',root=resolve(import.meta.dirname,'..');
const revision=process.env.GITHUB_SHA??'maintenance';
const url=path=>origin+path+'?deploy='+revision;
const ranks=['10','2','3','4','5','6','8','a','q'];
async function exact(path,expected){const response=await fetch(url(path),{cache:'no-store',signal:AbortSignal.timeout(15000)});assert.equal(response.status,200,path);const bytes=Buffer.from(await response.arrayBuffer());assert.deepEqual(bytes,expected,path);return bytes;}
let last;
for(let i=0;i<20;i++){try{for(const rank of ranks){const name='card-hearts-'+rank+'.png',data=await exact(HR_PREFIX+name,await readFile(resolve(root,HR_PREFIX.slice(1),name)));assert.equal(createHash('sha1').update('blob '+data.length+'\0').update(data).digest('hex'),HR_ART[name].blob);}
for(const name of ['hearts-local.js','hearts-network.js','hearts-rules.js','hearts-art.js'])await exact('/core/'+name,await readFile(resolve(root,'core',name)));
last=null;break;}catch(e){last=e;if(i<19)await new Promise(r=>setTimeout(r,15000));}}
if(last)throw last;
const browser=await chromium.launch();try{const page=await browser.newPage();await page.goto(url('/games/hearts/play'));const rules=page.getByRole('button',{name:'Rules',exact:true});await rules.click();const dialog=page.getByRole('dialog',{name:'Hearts rules'});await dialog.waitFor();assert.equal(await dialog.getByRole('button',{name:'Print Rules'}).count(),1);await dialog.getByRole('button',{name:'Close'}).click();console.log('PASS: nine live replacement PNGs, four exact Hearts runtime modules and live printable rules dialog');}finally{await browser.close();}
