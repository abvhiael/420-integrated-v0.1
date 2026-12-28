// Isolated TB-05 publication: use the exact TB-01 validated art pipeline.
import {mkdir,copyFile,readdir,stat} from "node:fs/promises";
import {resolve,dirname} from "node:path";
import {fileURLToPath} from "node:url";
import {publishTarabishArt,verifyPublishedTarabishArt} from "../../../bong-goggles/web/scripts/tarabish-art-publish.mjs";
const here=dirname(fileURLToPath(import.meta.url)),repo=resolve(here,"../../.."),web=resolve(repo,"bong-goggles/web");
const dest=process.argv[2];if(!dest)throw Error("Usage: node stage.mjs <empty staging directory>");
const out=resolve(dest);await mkdir(out,{recursive:true});if((await readdir(out)).length)throw Error("Stage must be empty");
await publishTarabishArt(web,out);const art=await verifyPublishedTarabishArt(web,out);
await mkdir(resolve(out,"tabletop"));
for(const name of ["index.html","table.css","entry.mjs","table.mjs","local-session.mjs","rules.html"])await copyFile(resolve(here,name),resolve(out,"tabletop",name));
await copyFile(resolve(web,"core/tarabish-art.js"),resolve(out,"tabletop/art.mjs"));
for(const name of ["engine.mjs","ai.mjs"])await copyFile(resolve(here,"..",name),resolve(out,name));
console.log(JSON.stringify({art,tabletopFiles:9,entry:"tabletop/index.html",bytes:(await Promise.all(["index.html","table.css","entry.mjs","table.mjs","art.mjs","local-session.mjs","rules.html"].map(n=>stat(resolve(out,"tabletop",n))))).reduce((n,x)=>n+x.size,0)},null,2));
