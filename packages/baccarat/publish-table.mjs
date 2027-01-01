// Explicit isolated qualification publication; no shared build or catalogue activation.
import {resolve,dirname} from 'node:path';
import {mkdir,copyFile,readFile} from 'node:fs/promises';
import {publishBaccaratArt} from '../../bong-goggles/web/scripts/baccarat-art-publish.mjs';
import assert from 'node:assert/strict';
const root=resolve(import.meta.dirname,'../..');
export async function publishTable(out){out=resolve(out);const web=resolve(root,'bong-goggles/web');const result=await publishBaccaratArt(web,out);const dir=resolve(out,'games/baccarat');await mkdir(dir,{recursive:true});const sources={'index.html':'packages/baccarat/ui/index.html','table.css':'packages/baccarat/ui/table.css','table.mjs':'packages/baccarat/ui/table.mjs','table-controller.mjs':'packages/baccarat/table-controller.mjs','engine.mjs':'packages/baccarat/engine.mjs','shoe.mjs':'packages/baccarat/shoe.mjs','chips.mjs':'packages/baccarat/chips.mjs','art.js':'bong-goggles/web/core/baccarat-art.js'};for(const [name,source] of Object.entries(sources)){const from=resolve(root,source),to=resolve(dir,name);await copyFile(from,to);assert.ok((await readFile(from)).equals(await readFile(to)),name);}return {route:'/games/baccarat/',artwork:result.runtimeCount,files:Object.keys(sources)};}
if(process.argv[1]&&resolve(process.argv[1])===resolve(import.meta.filename)){if(!process.argv[2])throw Error('Usage: node packages/baccarat/publish-table.mjs OUTPUT');console.log(JSON.stringify(await publishTable(process.argv[2])));}
