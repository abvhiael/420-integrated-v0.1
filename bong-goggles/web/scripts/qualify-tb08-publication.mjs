import assert from 'node:assert/strict';
import {mkdir,cp,writeFile,access} from 'node:fs/promises';
import {resolve} from 'node:path';
import {pathToFileURL} from 'node:url';
import {publishTarabishLocal} from './tarabish-local-publish.mjs';
import {publishTarabishArt} from './tarabish-art-publish.mjs';
import {renderGameCatalogue,renderClassicGamePage} from '../core/games-ui.js';
import {renderClassicsCatalogue} from '../core/classics-ui.js';
const web=resolve(import.meta.dirname,'..'),out=resolve(process.env.TB08_DIST);
await mkdir(out,{recursive:true});await cp(resolve(web,'core'),resolve(out,'core'),{recursive:true});
await writeFile(resolve(out,'package.json'),'{"type":"module"}');
for(const page of [renderGameCatalogue(),renderClassicGamePage('tarabish'),renderClassicsCatalogue()]){
 assert(!page.includes('/games/tarabish/online/'));assert(!page.includes('/games/tarabish/play/'));
}
await publishTarabishLocal(web,out,{activation:'disabled'});
await assert.rejects(access(resolve(out,'games/tarabish/online/index.html')));
await assert.rejects(publishTarabishLocal(web,out,{activation:'restricted-acceptance',production:true}),/TB-11/);
await publishTarabishArt(web,out);
await publishTarabishLocal(web,out,{activation:'restricted-acceptance'});
const games=await import(pathToFileURL(resolve(out,'core/games-ui.js'))),classics=await import(pathToFileURL(resolve(out,'core/classics-ui.js')));
for(const [name,page] of [['catalogue',games.renderGameCatalogue()],['detail',games.renderClassicGamePage('tarabish')],['classics',classics.renderClassicsCatalogue()]]){
 assert(page.includes('/games/tarabish/play/'));assert(page.includes('/games/tarabish/online/'));assert(page.includes('Tarabish'));
 await writeFile(resolve(out,name+'.html'),'<!doctype html><meta name="viewport" content="width=device-width"><main>'+page+'</main>');
}
await access(resolve(out,'games/tarabish/play/index.html'));await access(resolve(out,'games/tarabish/online/index.html'));
console.log('TB08 PUBLICATION PASS: disabled and production lock, three catalogue surfaces, local and online routes, approved artwork');
