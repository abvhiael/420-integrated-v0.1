import test from 'node:test';
import assert from 'node:assert/strict';
import {mkdtemp,readFile,rm} from 'node:fs/promises';
import {tmpdir} from 'node:os';
import {resolve} from 'node:path';
import {refreshedCatalogueLogoPaths,refreshedCatalogueLogoBudget,chessLogoSource,chessLogoOutput,publishRefreshedCatalogueLogos,publishRefreshedChessLogo,verifyRefreshedCatalogueLogos,verifyRefreshedLogo} from '../scripts/catalogue-refresh-art.mjs';
import {publishCrazyEightsArt,verifyCrazyEightsArt} from '../scripts/crazy-eights-art-publish.mjs';
import {publishEuchreArt,verifyPublishedEuchreArt} from '../scripts/euchre-art-publish.mjs';
import {publishCheckersArt,verifyCheckersArt} from '../scripts/checkers-art.mjs';
import {readdir} from 'node:fs/promises';
test('Four redesigned catalogue logos preserve approved originals and legacy gameplay artwork',async()=>{
 const root=resolve(import.meta.dirname,'..'),out=await mkdtemp(resolve(tmpdir(),'bg-refreshed-logos-'));
 try{
  await publishCrazyEightsArt(root,out);await publishEuchreArt(root,out);await publishCheckersArt(root,out);
  await publishRefreshedCatalogueLogos(root,out);await publishRefreshedChessLogo(root,out);
  assert.equal(await verifyRefreshedCatalogueLogos(root,out),refreshedCatalogueLogoBudget);
  assert.ok(await verifyCrazyEightsArt(out)>0);assert.ok(await verifyPublishedEuchreArt(root,out)>0);
  const files=(await readdir(out,{recursive:true,withFileTypes:true})).filter(x=>x.isFile()).map(x=>resolve(x.parentPath,x.name).slice(out.length+1).replaceAll('\\','/'));
  assert.ok(await verifyCheckersArt(out,files)>0);
  for(const path of [chessLogoSource,...refreshedCatalogueLogoPaths]){
   const source=await readFile(resolve(root,path)),tampered=Buffer.from(source);tampered[tampered.length-1]^=1;
   await assert.rejects(verifyRefreshedLogo(path,tampered),/Invalid or altered/);
   if(path!==chessLogoSource)assert.deepEqual(await readFile(resolve(out,path)),source);
  }
  assert.ok((await readFile(resolve(out,chessLogoOutput))).length<=100*1024);
  for(const path of ['assets/games/checkers/ui/checkers-header-logo.webp','assets/games/crazy-eights/logos/crazy-eights-wordmark-primary.png','assets/games/euchre/logos/euchre-wordmark-primary.png'])assert.ok((await readFile(resolve(out,path))).length>0,path);
 }finally{await rm(out,{recursive:true,force:true});}
});
