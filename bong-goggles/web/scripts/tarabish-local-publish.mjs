import {mkdir,copyFile,writeFile} from "node:fs/promises";
import {resolve} from "node:path";
export async function publishTarabishLocal(web,out,{activation="disabled",production=false}={}){
 if(!["disabled","restricted-acceptance","production-local"].includes(activation))throw Error("Invalid Tarabish activation");
 if(activation==="disabled")return {enabled:false};
 if(activation==="restricted-acceptance"&&production||activation==="production-local"&&!production)throw Error("Tarabish production activation requires TB-11 authorization and local-only production context");
 const localOnly=activation==="production-local";
 const source=resolve(web,"../../packages/tarabish"),dest=resolve(out,"games/tarabish");
 await mkdir(resolve(dest,"play"),{recursive:true});
 for(const name of ["engine.mjs","ai.mjs"])await copyFile(resolve(source,name),resolve(dest,name));
 for(const name of ["index.html","table.css","entry.mjs","table.mjs","local-session.mjs","rules.html"])await copyFile(resolve(source,"tabletop",name),resolve(dest,"play",name));
 await copyFile(resolve(web,"core/tarabish-art.js"),resolve(dest,"play/art.mjs"));
 await mkdir(resolve(dest,"online"),{recursive:true});
 await copyFile(localOnly?resolve(web,"scripts/tarabish-online-locked.html"):resolve(source,"tabletop","online.html"),resolve(dest,"online/index.html"));
 await mkdir(resolve(out,"core"),{recursive:true});
 await writeFile(resolve(out,"core/tarabish-release.js"),"export const TB_LOCAL_ENABLED=true;\nexport const TB_LOCAL_ONLY="+String(localOnly)+";\n");
 return {enabled:true,entry:"games/tarabish/play/index.html",rules:"games/tarabish/play/rules.html"};
}
