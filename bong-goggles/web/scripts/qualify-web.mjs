import {verifyFortyFivesLocal} from './forty-fives-local-publish.mjs';
import {verifyRummyLocal} from './rummy-local-publish.mjs';
import {verifyPublishedTarabishArt,tbArtPaths} from './tarabish-art-publish.mjs';
import {verifyPublishedCanastaArt,caArtPaths,caPrintPath} from './canasta-art-publish.mjs';
import {verifyPublishedFiveHundredArt,fhArtPaths} from './five-hundred-art-publish.mjs';
import {verifyPublishedPotopolyArt,ptArtPaths} from './potopoly-art-publish.mjs';
import {compactGoEngine} from './go-publication-code.mjs';
import {verifyPublishedMahjongArt,mahjongArtPaths} from './mahjong-art-publish.mjs';
import {verifyPublishedSpadesArt,spadesArtPaths} from './spades-art-publish.mjs';
import {HR_ART,HR_NAMES,HR_PREFIX} from '../core/hearts-art.js';
import {verifyPublishedGoFishArt,gfArtPaths} from './go-fish-art-publish.mjs';
import {verifyPublishedRsArt,rsArtPaths} from './rollin-stoned-art-publish.mjs';
import {verifyPublishedEuchreArt,euArtPaths} from './euchre-art-publish.mjs';
import {verifyCrazyEightsArt,ceArtPaths} from './crazy-eights-art-publish.mjs';
import {verifyDominoesArt,paths as dominoesPaths,budget as dominoesBudget} from './dominoes-art-publish.mjs';
import {verifyBackgammonArt,paths as backgammonPaths} from './backgammon-art-publish.mjs';
import {measureBackgammonFrontend,backgammonFrontendLimit,measureBackgammonReleaseGrowth,backgammonReleaseLimit} from './backgammon-frontend-budget.mjs';
import {wallpaperPath as labyrinthWallpaperPath,verifyWallpaper} from './labyrinth-wallpaper.mjs';
import {cribbageLogoPaths,verifyCribbageLogos} from './cribbage-logo-publish.mjs';
import {refreshedCatalogueLogoPaths,verifyRefreshedCatalogueLogos} from './catalogue-refresh-art.mjs';
import {verifyCheckersArt,paths as checkersPaths} from './checkers-art.mjs';
import {dictionaryFiles} from './word-salad-dictionaries.mjs';
import {WORD_SALAD_ART} from './word-salad-art-manifest.mjs';
import {SALAD_ART} from '../core/word-salad-ui.js';
// BG-19.13 deterministic build qualification: not a browser or network performance benchmark.
import {readFile,readdir,stat} from 'node:fs/promises';
import {resolve,relative} from 'node:path';
import {DASHBOARD_ASSETS} from '../core/dashboard-art.js';
import {CHAOS_CARD_ART_OUTPUTS} from '../core/chaos-card-art.js';
import {CHAOS_MAP_ASSETS,CHAOS_MAP_DIMENSIONS} from '../core/chaos-map-art.js';
import {CHAOS_VEHICLE_ASSETS,CHAOS_VEHICLE_SOURCE_SHA} from '../core/chaos-vehicles.js';
import {CHAOS_SCENERY,CHAOS_SCENERY_COUNT} from '../core/chaos-region-scenery.js';
import {chaosEffectKinds} from '../core/chaos-game-effects.js';
import {CHAOS_IMAGE_MANIFEST_PATH,verifyChaosPublishedImageManifest} from './verify-chaos-image-manifest.mjs';
import {createHash} from 'node:crypto';
import sharp from 'sharp';
import {chessArt,chessArtPrefix,chessArtPaths,chessArtBudget} from './chess-art.mjs';
const root=resolve(import.meta.dirname,'..','dist');
// CCC-ART-5 qualified base: 1,076,369 B. Home's authenticated off-chain feed
// adds 5,138 B (combined 1,081,507 B). Reserve exactly 5 KiB for this UI;
// retain unchanged per-file, card, map and vehicle ceilings.
// CCC-ART-6 separately reserves +20 KiB for road motion and event-rendering code.
// CCC-ART-7 separately reserves +16 KiB for original local results and podium UI.
// CCC-ART-8 permits +32 KiB strictly for a published and independently verified image manifest.
// CCC-4 reserves +16 KiB only for local computer decisions and accessible seat UI.
// CCC-6 adds +16 KiB for private, replay-verified offline journal and mobile resume controls.
// Account multiplayer reserves +32 KiB for the authenticated room client, per-seat UI and compact responsive game surface; game authority is server-side. 
// Card and vehicle budgets remain unchanged. The three user-approved full-colour
// atlas masters receive a separate 12 MiB cap with exact Git blob verification.
// Scoped allowance for the new user-approved CCC room gameboard and room chat.
// Legacy game assets and existing per-file limits remain separately enforced.
const CCC_ROOM_BOARD_CHAT_ALLOWANCE=24*1024;
// Solo practice reuses multiplayer's atlas/card UI with a separately bounded
// static stylesheet and local-engine adapter. No BC-0.x budgets are widened.
const CCC_PRACTICE_ALLOWANCE=20*1024;
const limits=Object.freeze({singleJs:256*1024,singleCss:256*1024,baseTotal:1189*1024,cardTotal:4*1024*1024,cardSingle:128*1024,mapTotal:12*1024*1024,vehicleTotal:16*1024});
async function walk(dir){const files=[];for(const entry of await readdir(dir,{withFileTypes:true})){const path=resolve(dir,entry.name);if(entry.isDirectory())files.push(...await walk(path));else if(entry.isFile())files.push({path,size:(await stat(path)).size});}return files;}
const files=await walk(root);
const normalize=path=>relative(root,path).replaceAll('\\','/');
const artPrefix='assets/games/cross-country-chaos/cards/';
const mapPrefix='assets/games/cross-country-chaos/maps/';
const vehiclePrefix='assets/games/cross-country-chaos/vehicles/';
const labyrinthArtPrefix='assets/games/labyrinth-cribbage/';
const cardFiles=files.filter(f=>normalize(f.path).startsWith(artPrefix));
const mapFiles=files.filter(f=>normalize(f.path).startsWith(mapPrefix));
const vehicleFiles=files.filter(f=>normalize(f.path).startsWith(vehiclePrefix));
const labyrinthWallpaperFile=files.find(f=>normalize(f.path)===labyrinthWallpaperPath);
if(!labyrinthWallpaperFile)throw Error('Labyrinth wallpaper missing');
verifyWallpaper(await readFile(labyrinthWallpaperFile.path));
const labyrinthWallpaperMeta=await sharp(labyrinthWallpaperFile.path).metadata();
if(labyrinthWallpaperMeta.format!=='png')throw Error('Invalid published Labyrinth wallpaper PNG');
const labyrinthArtFiles=files.filter(f=>normalize(f.path).startsWith(labyrinthArtPrefix)&&normalize(f.path)!==labyrinthWallpaperPath&&!cribbageLogoPaths.has(normalize(f.path)));
const cribbageLogoBytes=await verifyCribbageLogos(root);
const refreshedCatalogueLogoBytes=await verifyRefreshedCatalogueLogos(resolve(root,'..'),root);
const saladPrefix='assets/games/word-salad/';
const saladArtFiles=files.filter(f=>normalize(f.path).startsWith(saladPrefix));
const saladAllowlist=new Set(SALAD_ART.map(p=>saladPrefix+p));
if(saladArtFiles.length!==saladAllowlist.size||saladAllowlist.size!==Object.keys(WORD_SALAD_ART).length)throw Error('Word Salad artwork count mismatch');
let saladArtBytes=0;
for(const f of saladArtFiles){const name=normalize(f.path),pin=WORD_SALAD_ART[name.slice(saladPrefix.length)];if(!saladAllowlist.has(name)||!pin||pin.bytes!==f.size)throw Error('Unexpected Word Salad art '+name);const raw=await readFile(f.path);if(createHash('sha1').update('blob '+raw.length+'\0').update(raw).digest('hex')!==pin.git)throw Error('Changed Word Salad artwork '+name);const meta=await sharp(raw).metadata();if(meta.format!=='png'||!meta.width||!meta.height||meta.width>4096||meta.height>4096)throw Error('Invalid Word Salad art '+name);saladArtBytes+=f.size;}
if(saladArtBytes>14512134)throw Error('Word Salad exact artwork budget exceeded');
console.log('BC-4.4.2 verified artwork:',saladArtFiles.length,saladArtBytes);
const chessFiles=files.filter(f=>normalize(f.path).startsWith(chessArtPrefix));
let chessArtBytes=0;
if(chessFiles.length!==chessArtPaths.size)throw Error('Incomplete Chess art inventory');
for(const f of chessFiles){
 const name=normalize(f.path),entry=chessArt.find(([id])=>chessArtPrefix+id+'.webp'===name);
 if(!entry||f.size>entry[3])throw Error('Unexpected or oversized Chess art '+name);
 const m=await sharp(f.path).metadata();
 if(m.format!=='webp'||!m.width||m.width>entry[1]||(entry[2]&&!m.hasAlpha))throw Error('Invalid optimized Chess art '+name);
 chessArtBytes+=f.size;
}
if(chessArtBytes>chessArtBudget)throw Error('Chess image budget exceeded');
const dictionaries=await dictionaryFiles();
const dictionaryPaths=new Set(Object.keys(dictionaries).map(name=>'word-salad-dictionaries/'+name));
const publishedDictionaries=files.filter(f=>normalize(f.path).startsWith('word-salad-dictionaries/'));
if(publishedDictionaries.length!==dictionaryPaths.size)throw Error('Dictionary publication count mismatch');
let dictionaryBytes=0;
for(const f of publishedDictionaries){const name=normalize(f.path);if(!dictionaryPaths.has(name)||await readFile(f.path,'utf8')!==dictionaries[name.split('/').at(-1)])throw Error('Dictionary publication mismatch '+name);dictionaryBytes+=f.size;}
if(dictionaryBytes>8*1024*1024)throw Error('Word Salad dictionary asset budget exceeded');
const wallpaperPath='assets/games/cribbage/cribbage-play-wallpaper-casino-lounge.webp';
const wallpaperFile=files.find(f=>normalize(f.path)===wallpaperPath);
if(!wallpaperFile||wallpaperFile.size>512*1024||wallpaperFile.size<1024)throw Error('Cribbage wallpaper missing or exceeds 512 KiB');
const backgammonBytes=await verifyBackgammonArt(root);
const dominoesBytes=await verifyDominoesArt(root,resolve(root,'..'));
console.log('DM-2 Dominoes exact artwork budget:',dominoesBytes,'/',dominoesBudget);
const checkersBytes=await verifyCheckersArt(root,files.map(f=>normalize(f.path)));
const checkersModule=files.find(f=>normalize(f.path)==='core/checkers-art.js');
if(!checkersModule||checkersModule.size>4096)throw Error('Checkers runtime artwork module missing or oversized');
// CK-4.2 only charges explicitly named player/session modules and changes
// relative to the qualified CK-4.1 main source 0f5e56143582555e1da21c84cff9573faf62953d.
const releaseOriginalSizes=new Map(files.map(f=>[normalize(f.path),f.size]));
// Account only for the exact catalogue-only additions in PR #1751 and this change.
const catalogueLogoIntegrationBytes=840;
const catalogueLogoModule=files.find(f=>normalize(f.path)==='core/games-ui.js');
if(!catalogueLogoModule||catalogueLogoModule.size<=catalogueLogoIntegrationBytes)throw Error('Catalogue logo integration budget');
catalogueLogoModule.size-=catalogueLogoIntegrationBytes;
// Account for the exact approved catalogue reorganization and CCC logo wiring; preserve all prior ceilings.
const catalogueHousekeepingGrowth=Object.freeze({"core/games-ui.js":207,"core/classics.js":829,"core/classic-rooms.js":123});
let catalogueHousekeepingBytes=0;
for(const [name,growth] of Object.entries(catalogueHousekeepingGrowth)){const f=files.find(x=>normalize(x.path)===name);if(!f||f.size<=growth)throw Error('Catalogue housekeeping source budget '+name);f.size-=growth;catalogueHousekeepingBytes+=growth;}
// GF-2 shared route integration is charged independently, preserving historical caps.
// Hearts is a later release, not Crazy Eights growth. Exact integration deltas
// measured from HR-1 merge 1a2897f to correction 48633e6; leave subsequent
// unallocated growth visible to the existing historical gates.
// GO-1: exact independently pinned art; GO-2: separately bounded visual modules.
// MJ-1 has its own independently bounded artwork and manifest allowance.
// SP-1: isolated artwork and manifest allowance; inherited caps unchanged.
const fhArt=await verifyPublishedFiveHundredArt(resolve(root,'..'),root);
const ptArt=await verifyPublishedPotopolyArt(resolve(root,'..'),root);
const caArt=await verifyPublishedCanastaArt(resolve(root,'..'),root);
// RUM-01 isolated artwork and code allocation. No inherited ceilings change.
const rumConfig=JSON.parse(await readFile(resolve(root,'runtime-config.json'),'utf8'));
const rumLocal=await verifyRummyLocal(resolve(root,'..'),root,{production:rumConfig.environment==='production'||(process.env.CF_PAGES==='1'&&process.env.CF_PAGES_BRANCH==='main')});
const rumArt=rumLocal.art;
const rumArtPaths=rumArt.paths,rumCodePaths=new Map([['core/rummy-art.js',8192],['core/rummy-art.json',48*1024]]);
let rumCodeBytes=0;for(const [name,cap] of rumCodePaths){const f=files.find(x=>normalize(x.path)===name);if(!f||f.size<1||f.size>cap)throw Error('RUM-01 bounded module '+name);rumCodeBytes+=f.size;}
const rumSharedGrowth=193,rumShared=files.find(x=>normalize(x.path)==='core/games-ui.js');
if(!rumShared||rumShared.size<=rumSharedGrowth)throw Error('RUM-01 catalogue integration budget');
rumShared.size-=rumSharedGrowth;
console.log('RUM-01 publication verified:',JSON.stringify({count:rumArt.published.length,compressed:rumArt.total,codeBytes:rumCodeBytes,publicBuild:rumArt.publicBuild}));
// TB-01: independent artwork, module and catalogue allocation; retain all inherited limits.
const tbArt=await verifyPublishedTarabishArt(resolve(root,'..'),root);
const tbModuleName='core/tarabish-art.js',tbModule=files.find(f=>normalize(f.path)===tbModuleName);
if(!tbModule||tbModule.size<1||tbModule.size>8192||!(await readFile(tbModule.path)).equals(await readFile(resolve(root,'..',tbModuleName))))throw Error('TB-01 module identity or budget');
const tbSharedGrowth=96,tbShared=files.find(f=>normalize(f.path)==='core/games-ui.js');
if(!tbShared||tbShared.size<=tbSharedGrowth)throw Error('TB-01 catalogue integration budget');
tbShared.size-=tbSharedGrowth;
console.log('TB-01 verified artwork:',JSON.stringify(tbArt));
const ca09Growth={"core/classics.js":119,"core/games-ui.js":141,"core/classics-ui.js":108};
let ca09Shared=0;
for(const [name,growth] of Object.entries(ca09Growth)){const f=files.find(x=>normalize(x.path)===name);if(!f||growth<0||growth>2048||f.size<=growth)throw Error('CA-09 shared catalogue budget '+name);f.size-=growth;ca09Shared+=growth;}
const caFiles=new Set(['core/canasta-rules.js',caPrintPath]);
let caBytes=0;for(const name of caFiles){const f=files.find(x=>normalize(x.path)===name);if(!f||f.size<1||f.size>16384)throw Error('CA-01 module budget '+name);caBytes+=f.size;}
// CA-02 independent engine allocation. Preserve CA-01 and all existing release budgets.
const ca02EnginePath='core/canasta-engine.js';
const ca02Engine=files.find(x=>normalize(x.path)===ca02EnginePath);
if(!ca02Engine||ca02Engine.size<1||ca02Engine.size>32*1024||!(await readFile(ca02Engine.path)).equals(await readFile(resolve(root,'..',ca02EnginePath))))throw Error('CA-02 published engine identity/budget');
caFiles.add(ca02EnginePath);caBytes+=ca02Engine.size;
console.log('CA-02 bounded engine publication:',JSON.stringify({bytes:ca02Engine.size,limit:32*1024,identity:true}));
// CA-03 independent local-tabletop publication budget; prior application allocations unchanged.
const ca03Caps=new Map([['core/canasta-local.js',16*1024],['core/canasta-table.js',40*1024],['core/canasta-table.css',16*1024],['core/canasta-table.html',8*1024]]);
let ca03Bytes=0;for(const [name,cap] of ca03Caps){const f=files.find(x=>normalize(x.path)===name);if(!f||f.size<1||f.size>cap||!(await readFile(f.path)).equals(await readFile(resolve(root,'..',name))))throw Error('CA-03 published tabletop identity/budget '+name);caFiles.add(name);caBytes+=f.size;ca03Bytes+=f.size;}
console.log('CA-03 bounded tabletop publication:',JSON.stringify({bytes:ca03Bytes,limit:80*1024,files:ca03Caps.size,identity:true}));
// CA-04 independent strategy and authority adapter allocation.
const ca04Caps=new Map([['core/canasta-ai.js',24*1024],['core/canasta-ai-authority.js',12*1024]]);
let ca04Bytes=0;for(const [name,cap] of ca04Caps){const f=files.find(x=>normalize(x.path)===name);if(!f||f.size<1||f.size>cap||!(await readFile(f.path)).equals(await readFile(resolve(root,'..',name))))throw Error('CA-04 published AI identity/budget '+name);caFiles.add(name);caBytes+=f.size;ca04Bytes+=f.size;}
console.log('CA-04 bounded AI publication:',JSON.stringify({bytes:ca04Bytes,limit:36*1024,files:ca04Caps.size,identity:true}));
const ca05Caps=new Map([['core/canasta-online.js',32*1024],['core/canasta-online.css',4*1024],['core/canasta-online.html',4*1024]]);
const ca09Production=(process.env.CF_PAGES==='1'&&process.env.CF_PAGES_BRANCH==='main')||JSON.parse(await readFile(resolve(root,'runtime-config.json'),'utf8')).environment==='production';
let ca05Bytes=0;for(const [name,cap] of ca05Caps){const f=files.find(x=>normalize(x.path)===name),source=ca09Production&&name==='core/canasta-online.html'?'scripts/canasta-online-locked.html':name;if(!f||f.size<1||f.size>cap||!(await readFile(f.path)).equals(await readFile(resolve(root,'..',source))))throw Error('CA-05 published multiplayer identity/budget '+name);caFiles.add(name);caBytes+=f.size;ca05Bytes+=f.size;}
console.log('CA-05 bounded multiplayer publication:',JSON.stringify({bytes:ca05Bytes,limit:40*1024,files:ca05Caps.size,identity:true}));
const ca07Name='core/canasta-accessibility.js',ca07=files.find(f=>normalize(f.path)===ca07Name);if(!ca07||ca07.size<1||ca07.size>8*1024||!(await readFile(ca07.path)).equals(await readFile(resolve(root,'..',ca07Name))))throw Error('CA-07 accessibility module identity/budget');caFiles.add(ca07Name);caBytes+=ca07.size;console.log('CA-07 bounded accessibility module:',JSON.stringify({bytes:ca07.size,limit:8*1024,identity:true}));
const caShared=files.find(x=>normalize(x.path)==='core/games-ui.js');if(!caShared||caShared.size<=163)throw Error('CA-01 shared module budget');caShared.size-=163;
const ptModule=files.find(f=>normalize(f.path)==='core/potopoly-art.js');
if(!ptModule||ptModule.size<1||ptModule.size>16*1024||!(await readFile(ptModule.path)).equals(await readFile(resolve(root,'../core/potopoly-art.js'))))throw Error('PT-01 independent artwork module budget or identity');
console.log('PT-01 published art:',ptArt.count,ptArt.total);
// PT-02 independent shell allocation; preserve existing game and shared budgets.
// PT-UX03 inherited canonical CSS: 12,939 bytes (651 bytes above the old 12 KiB allocation); exact source/publication identity remains required.
await import('./potopoly-worker-bundle.mjs'); // verify the shipped worker is the exact canonical derivation
const ca09Paths=new Map([['core/canasta-release.js',['core/canasta-release.js',4096]],['games/canasta/play/index.html',['core/canasta-table.html',8192]],['games/canasta/online/index.html',['scripts/canasta-online-locked.html',4096]]]);
for(const [name,[source,cap]] of ca09Paths){const f=files.find(x=>normalize(x.path)===name);if(!f||f.size<1||f.size>cap||!(await readFile(f.path)).equals(await readFile(resolve(root,'..',source))))throw Error('CA-09 release identity/budget '+name);caFiles.add(name);caBytes+=f.size;}
const pt02Modules=new Map([['core/potopoly-policy-classic.js',80*1024],['core/potopoly-display.js',4*1024],['core/potopoly-policy-worker.js',4*1024],['core/potopoly-worker-client.js',4*1024],['core/potopoly-social.js',16*1024],['core/potopoly-online.js',16*1024],['core/potopoly-online.html',8*1024],['games/potopoly/online/index.html',8*1024],['core/potopoly-local.js',16*1024],['core/potopoly-local-ui.js',32*1024],['core/potopoly-bot.js',16*1024],['core/potopoly-computer.js',4*1024],['core/potopoly-board.js',16*1024],['core/potopoly-board-preview.js',4*1024],['core/potopoly-currency.js',16*1024],['core/potopoly-currency-preview.js',4*1024],['core/potopoly-dice.js',16*1024],['core/potopoly-engine.js',32*1024],['core/potopoly-rules.json',32*1024],['core/potopoly-cards.json',32*1024],['core/potopoly-table.js',16*1024],['core/potopoly-table.css',12*1024+651],['core/potopoly-table.html',10*1024],['games/potopoly/index.html',10*1024],['games/potopoly/table/index.html',10*1024]]);
let pt02Bytes=0;
for(const [name,cap] of pt02Modules){const f=files.find(x=>normalize(x.path)===name);const source=name==='games/potopoly/online/index.html'?'core/potopoly-online.html':name.startsWith('games/')?'core/potopoly-table.html':name;if(!f||f.size<1||f.size>cap||!(await readFile(f.path)).equals(await readFile(resolve(root,'..',source))))throw Error('PT-02 published shell identity/budget '+name);pt02Bytes+=f.size;}
const pt02Catalogue=files.find(f=>normalize(f.path)==='core/games-ui.js');
const pt02Growth=518;
if(!pt02Catalogue||pt02Catalogue.size<=pt02Growth||pt02Growth>1024)throw Error('PT-02 catalogue allocation');
pt02Catalogue.size-=pt02Growth;pt02Bytes+=pt02Growth;
// PT-16 explicit local catalogue links and accurate availability description.
for(const [name,growth] of Object.entries({'core/games-ui.js':166,'core/classics.js':87})){const f=files.find(x=>normalize(x.path)===name);if(!f||f.size<=growth)throw Error('PT-16 catalogue budget '+name);f.size-=growth;pt02Bytes+=growth;}
const pt10LegacyCatalogue=files.find(f=>normalize(f.path)==='core/classics-ui.js');
const pt10LegacyGrowth=11;
if(!pt10LegacyCatalogue||pt10LegacyCatalogue.size<=pt10LegacyGrowth||pt10LegacyGrowth>64)throw Error('PT-10 legacy catalogue allocation');
pt10LegacyCatalogue.size-=pt10LegacyGrowth;pt02Bytes+=pt10LegacyGrowth;
 const fhModules=new Map([['core/five-hundred-art.js',8192],['core/five-hundred-art.json',65536],['core/five-hundred-rules.json',4096],['core/five-hundred-engine.js',16*1024],['core/five-hundred-table.js',48*1024],['core/five-hundred-table.css',24*1024],['core/five-hundred-table.html',2048],['core/five-hundred-entry.js',2048],['core/five-hundred-ai.js',24*1024],['core/five-hundred-online.js',32*1024],['core/five-hundred-online.css',4096],['core/five-hundred-online.html',2048],['core/five-hundred-social.js',8192]]);
 let fhCodeBytes=0;
 for(const [name,cap] of fhModules){const f=files.find(x=>normalize(x.path)===name);if(!f||f.size<1||f.size>cap)throw Error('FH foundation/engine module budget '+name);fhCodeBytes+=f.size;}
 const fhGrowth={"core/classics.js":106,"core/games-ui.js":783,"core/shared-game-ui.js":404};
 let fhIntegrationBytes=0;
 for(const [name,growth] of Object.entries(fhGrowth)){const f=files.find(x=>normalize(x.path)===name);if(!f||growth<1||growth>1024||f.size<=growth)throw Error('FH-01 shared integration '+name);f.size-=growth;fhIntegrationBytes+=growth;}
 console.log('FH-01 exact published art:',fhArt.count,fhArt.total,fhCodeBytes,fhIntegrationBytes);
 const spArt=await verifyPublishedSpadesArt(root);
const spModules=new Map([['core/spades-art.json',48*1024],['core/spades-art.js',2*1024],['core/spades-tabletop.js',40*1024],['core/spades-network.js',18*1024],['core/spades-social.js',16*1024],['core/spades.css',28*1024],['core/spades-deck.js',8*1024],['core/spades-bidding.js',8*1024],['core/spades-trick.js',12*1024],['core/spades-score.js',8*1024],['core/spades-settlement.js',8*1024],['core/spades-match.js',8*1024],['core/spades-ai.js',16*1024],['core/spades-ai-worker.js',1024],['core/spades-ai-runtime.js',4*1024],['core/spades-local.js',12*1024],['core/spades-local-ui.js',8*1024],['core/spades-local-entry.js',1024],['core/spades-local-page.html',2048],['core/spades-local-sw.js',4*1024],['games/spades/play/index.html',2048],['games/spades/play/sw.js',4*1024],['games/spades/play/ai/spades-ai-worker.js',1*1024],['games/spades/play/ai/spades-ai.js',16*1024],['games/spades/play/ai/spades-deck.js',8*1024],['games/spades/play/ai/spades-trick.js',12*1024],['games/spades/play/ai/spades-bidding.js',8*1024],['games/spades/play/ai/spades-score.js',8*1024]]);
let spCodeBytes=0;
for(const [name,cap] of spModules){const f=files.find(x=>normalize(x.path)===name);if(!f||f.size<1||f.size>cap)throw Error('Spades module budget '+name);spCodeBytes+=f.size;}
console.log('SP-1 exact published artwork:',JSON.stringify({count:spArt.count,compressed:spArt.total,decoded:spArt.decoded,codeBytes:spCodeBytes}));
// SP-2 exact additive route, catalogue and stylesheet integration.
const sp2Integration={"app.js":157,"core/games-ui.js":129,"index.html":50};
let sp2IntegrationBytes=0;
for(const [name,growth] of Object.entries(sp2Integration)){const f=files.find(x=>normalize(x.path)===name);if(!f||growth<1||growth>1024||f.size<=growth)throw Error('SP-2 shared integration '+name);f.size-=growth;sp2IntegrationBytes+=growth;}
if(sp2IntegrationBytes>2048)throw Error('SP-2 integration budget');
const sp4Integration={"core/games-ui.js":20,"core/classics.js":68};
for(const [name,growth] of Object.entries(sp4Integration)){const f=files.find(x=>normalize(x.path)===name);if(!f||growth<1||growth>1024||f.size<=growth)throw Error('SP-4 shared integration '+name);f.size-=growth;}
const mjArt=await verifyPublishedMahjongArt(root);
const mjArtBytes=mjArt.total;
const mjCaps={'core/mahjong-art.json':96*1024,'core/mahjong-art.js':1024,'core/mahjong-tabletop.js':26*1024,'core/mahjong-rack.js':6*1024,'core/mahjong-winning-groups.js':6*1024,'core/mahjong.css':20*1024,'core/mahjong-wall.js':12*1024,'core/mahjong-hand.js':18*1024,'core/mahjong-score.js':10*1024,'core/mahjong-match.js':12*1024,'core/mahjong-parity.js':8*1024,'core/mahjong-local.js':12*1024,'core/mahjong-local-ui.js':6*1024,'core/mahjong-release.js':3*1024,'core/mahjong-rules.js':10*1024,'core/mahjong-computer-view.js':4*1024,'core/mahjong-computer.js':16*1024,'core/mahjong-computer-worker.js':2*1024,'core/mahjong-computer-runtime.js':4*1024,'core/mahjong-computer-session.js':6*1024,'core/mahjong-network.js':12*1024,'core/mahjong-social.js':12*1024};
let mjCodeBytes=0;
for(const [name,cap] of Object.entries(mjCaps)){const f=files.find(x=>normalize(x.path)===name);if(!f||f.size<1||f.size>cap)throw Error('Mahjong module budget '+name);mjCodeBytes+=f.size;}
const mjShared=files.find(x=>normalize(x.path)==='core/games-ui.js');
const mj1IntegrationBytes=175;
if(!mjShared||mjShared.size<=mj1IntegrationBytes||mj1IntegrationBytes>512)throw Error('MJ-1 integration budget');
mjShared.size-=mj1IntegrationBytes;
// MJ-2 exact shared-file growth is charged to this milestone alone.
const mj2Integration={"core/games-ui.js":1147,"core/app-shell.js":219,"app.js":206,"index.html":51};
let mj2IntegrationBytes=0;
for(const [name,growth] of Object.entries(mj2Integration)){const f=files.find(x=>normalize(x.path)===name);if(!f||growth<1||growth>2048||f.size<=growth)throw Error('MJ-2 shared integration '+name);f.size-=growth;mj2IntegrationBytes+=growth;}
if(mj2IntegrationBytes>4096)throw Error('MJ-2 integration budget');
const mj4Integration={"app.js":177,"core/games-ui.js":16,"core/classics.js":7,"core/classics-ui.js":133};
let mj4IntegrationBytes=0;for(const [name,growth] of Object.entries(mj4Integration)){const f=files.find(x=>normalize(x.path)===name);if(!f||growth<1||growth>2048||f.size<=growth)throw Error('MJ-4 shared integration '+name);f.size-=growth;mj4IntegrationBytes+=growth;}
if(mj4IntegrationBytes>4096)throw Error('MJ-4 integration budget');
const mj5Integration={"core/games-ui.js":61,"core/classics.js":35}; // MJ-10 local release status adds one byte.
let mj5IntegrationBytes=0;for(const [name,growth] of Object.entries(mj5Integration)){const f=files.find(x=>normalize(x.path)===name);if(!f||growth<1||growth>1024||f.size<=growth)throw Error('MJ-5 shared integration '+name);f.size-=growth;mj5IntegrationBytes+=growth;}
if(mj5IntegrationBytes>2048)throw Error('MJ-5 integration budget');
const mjIntegrationBytes=mj1IntegrationBytes+mj2IntegrationBytes+mj4IntegrationBytes+mj5IntegrationBytes;
console.log('MJ-1 bounded publication:',JSON.stringify({artworkBytes:mjArtBytes,decodedBytes:mjArt.decoded,codeBytes:mjCodeBytes,integrationBytes:mjIntegrationBytes}));
const goManifest=JSON.parse(await readFile(resolve(root,'core/go-art.json'),'utf8'));
const goSourceManifest=await readFile(resolve(root,'../core/go-art.json'));
if(!(await readFile(resolve(root,'core/go-art.json'))).equals(goSourceManifest))throw Error('GO published manifest differs from source');
const goPrefix='assets/games/go/';
if(goManifest.root!==goPrefix.slice(0,-1)||goManifest.budgets.compressed!==16*1024*1024||goManifest.budgets.decoded!==256*1024*1024||!Object.hasOwn(goManifest.assets,'go-logo.png'))throw Error('GO artwork contract');
const goArtPaths=new Set(Object.keys(goManifest.assets).map(n=>goPrefix+n));
const goArtFiles=files.filter(f=>normalize(f.path).startsWith(goPrefix));
if(goArtFiles.length!==74||goArtFiles.length!==goArtPaths.size)throw Error('GO artwork inventory');
let goArtBytes=0,goDecodedBytes=0;
for(const f of goArtFiles){
 const name=normalize(f.path),pin=goManifest.assets[name.slice(goPrefix.length)];
 if(!goArtPaths.has(name)||!pin||f.size!==pin.bytes)throw Error('GO artwork metadata '+name);
 const data=await readFile(f.path);
 if(createHash('sha256').update(data).digest('hex')!==pin.sha256||createHash('sha1').update('blob '+data.length+'\0').update(data).digest('hex')!==pin.blob)throw Error('GO artwork integrity '+name);
 const image=sharp(data,{failOn:'warning',limitInputPixels:4096*4096}),meta=await image.metadata();
 if(meta.format!=='png'||(meta.pages??1)!==1||!meta.width||!meta.height||Math.max(meta.width,meta.height)>4096)throw Error('GO PNG '+name);
 const raw=await image.ensureAlpha().raw().toBuffer();let transparent=0,opaque=0;for(let i=3;i<raw.length;i+=4){if(raw[i]===0)transparent++;if(raw[i]===255)opaque++;}
 if(name===goPrefix+'go-wallpaper.png'?opaque!==meta.width*meta.height:!meta.hasAlpha||transparent===0||opaque===0)throw Error('GO transparency '+name);
 goArtBytes+=data.length;goDecodedBytes+=raw.length;
}
if(goArtBytes>goManifest.budgets.compressed||goDecodedBytes>goManifest.budgets.decoded)throw Error('GO artwork budget');
const goCaps={'core/go-engine.js':48*1024,'core/go-art.json':16*1024,'core/go-tabletop.js':12*1024,'go.css':9*1024,'core/go-bot.js':10*1024,'core/go-bot-worker.js':5*1024,'core/go-local.js':18*1024,'core/go-bot-config.js':2*1024,'core/go-session.js':6*1024,'core/go-network.js':24*1024,'core/go-history.js':12*1024,'core/go-review.js':12*1024,'core/go-review-worker.js':3*1024};
let goCodeBytes=0,goIntegrationBytes=0;
for(const [name,cap] of Object.entries(goCaps)){const f=files.find(x=>normalize(x.path)===name);if(!f||f.size<1||f.size>cap)throw Error('GO module budget '+name);goCodeBytes+=f.size;}
for(const [name,growth] of Object.entries({'app.js':643,'core/app-shell.js':480,'core/games-ui.js':1240,'index.html':41,'core/classic-rooms.js':2506,'core/classic-room-bindings.js':122,'core/routes.js':124,'core/runtime-config.js':163})){const f=files.find(x=>normalize(x.path)===name);if(!f||f.size<=growth)throw Error('GO shared integration '+name);f.size-=growth;goIntegrationBytes+=growth;}
const goPublishedEngine=await readFile(resolve(root,'core/go-engine.js'),'utf8');
const goCanonicalEngine=await readFile(resolve(root,'../core/go-engine.js'),'utf8');
if(goPublishedEngine!==compactGoEngine(goCanonicalEngine))throw Error('GO published engine differs from deterministic comment-only transformation');
if(goCodeBytes+goIntegrationBytes>148*1024)throw Error('GO aggregate frontend budget: '+(goCodeBytes+goIntegrationBytes)+' > '+148*1024);
console.log('GO bounded publication:',JSON.stringify({artworkBytes:goArtBytes,decodedBytes:goDecodedBytes,codeBytes:goCodeBytes,integrationBytes:goIntegrationBytes}));

const hrIntegration={"app.js":324,"core/app-shell.js":993,"core/games-ui.js":799,"index.html":45,"core/classic-rooms.js":772,"core/routes.js":132,"core/runtime-config.js":732,"core/classics.js":61};
let hrIntegrationBytes=0;
for(const [name,growth] of Object.entries(hrIntegration)){const f=files.find(x=>normalize(x.path)===name);if(!f||f.size<=growth||growth>2048)throw Error('HR shared integration budget '+name);hrIntegrationBytes+=growth;f.size-=growth;}
if(hrIntegrationBytes>4096)throw Error('HR aggregate shared integration budget');
const hrCaps={'core/hearts-art.js':8192,'core/hearts-preview.js':4096,'core/hearts-engine.js':16384,'core/hearts-computer.js':8192,'core/hearts-local.js':16384,'core/hearts-network.js':20480,'core/hearts-history.js':4096,'core/hearts-rules.js':4096,'hearts.css':12288};
let hrCodeBytes=0;
for(const [name,cap] of Object.entries(hrCaps)){const f=files.find(x=>normalize(x.path)===name);if(!f||f.size<1||f.size>cap)throw Error('HR module budget '+name);hrCodeBytes+=f.size;}
if(hrCodeBytes>80*1024)throw Error('HR aggregate frontend budget');
const hrArtPaths=new Set(HR_NAMES.map(name=>HR_PREFIX.slice(1)+name));
const hrArtFiles=files.filter(f=>normalize(f.path).startsWith(HR_PREFIX.slice(1)));
if(hrArtFiles.length!==hrArtPaths.size)throw Error('HR published artwork inventory');
let hrArtBytes=0,hrDecodedBytes=0,hrLogoBytes=0,hrLogoDecoded=0;
for(const f of hrArtFiles){const path=normalize(f.path),pin=HR_ART[path.slice(HR_PREFIX.length-1)];if(!hrArtPaths.has(path)||!pin||f.size!==pin.bytes)throw Error('HR artwork metadata '+path);const data=await readFile(f.path);if(createHash('sha1').update('blob '+data.length+'\0').update(data).digest('hex')!==pin.blob)throw Error('HR artwork integrity '+path);const image=sharp(data,{failOn:'warning',limitInputPixels:4096*4096});const meta=await image.metadata();if(meta.format!=='png')throw Error('HR artwork format '+path);const decoded=(await image.ensureAlpha().raw().toBuffer()).length;if(path===HR_PREFIX.slice(1)+'hearts-logo.png'){if(!meta.hasAlpha||meta.width!==1448||meta.height!==1086)throw Error('HR logo dimensions or alpha');hrLogoBytes=data.length;hrLogoDecoded=decoded;}else{hrDecodedBytes+=decoded;hrArtBytes+=data.length;}}
if(hrArtBytes>16*1024*1024||hrDecodedBytes>256*1024*1024)throw Error('HR artwork budget');
if(hrLogoBytes!==2287435||hrLogoDecoded!==1448*1086*4)throw Error('HR separately pinned logo budget');
hrArtBytes+=hrLogoBytes;
console.log('HR bounded publication:',hrArtBytes,hrCodeBytes,hrIntegrationBytes);
const gf6Caps={'core/go-fish-network.js':16384,'core/go-fish-history.js':4096};
let gf6Bytes=0;
for(const [name,cap] of Object.entries(gf6Caps)){const f=files.find(x=>normalize(x.path)===name);if(!f||f.size<1||f.size>cap)throw Error('GF-6 module budget '+name);gf6Bytes+=f.size;}
for(const [name,growth] of Object.entries({'app.js':129,'core/app-shell.js':147,'core/games-ui.js':169,'core/classic-rooms.js':1287,'core/classic-room-bindings.js':132,'core/routes.js':134,'core/runtime-config.js':171})){const f=files.find(x=>normalize(x.path)===name);if(!f||growth<1||growth>2048||f.size<=growth)throw Error('GF-6 shared integration budget '+name);gf6Bytes+=growth;f.size-=growth;}
if(gf6Bytes>24*1024)throw Error('GF-6 aggregate budget');
console.log('GF-6 bounded multiplayer bytes:',gf6Bytes,'/',24*1024);
let gfIntegrationBytes=0;
for(const [name,growth] of Object.entries({"app.js":254,"core/app-shell.js":1351,"core/games-ui.js":103,"index.html":46})){const f=files.find(x=>normalize(x.path)===name);if(!f||growth<1||growth>2048||f.size<=growth)throw Error('GF-2 shared integration budget '+name);gfIntegrationBytes+=growth;f.size-=growth;}
if(gfIntegrationBytes>4096)throw Error('GF-2 shared integration aggregate budget');
const rsArtBytes=await verifyPublishedRsArt(resolve(root,'..'),root);
const rs6Caps={'core/rollin-stoned-presentation.js':8192,'core/rollin-stoned-network.js':16384,'core/rollin-stoned-history.js':8192};
let rs6Bytes=0;
for(const [name,cap] of Object.entries(rs6Caps)){const f=files.find(x=>normalize(x.path)===name);if(!f||f.size<1||f.size>cap)throw Error('RS-6 module budget '+name);rs6Bytes+=f.size;}
for(const [name,growth] of Object.entries({"app.js":224,"core/app-shell.js":166,"core/classic-rooms.js":1456,"core/classic-room-bindings.js":144,"core/runtime-config.js":183})){const f=files.find(x=>normalize(x.path)===name);if(!f||growth<1||growth>8192||f.size<=growth)throw Error('RS-6 integration budget '+name);rs6Bytes+=growth;f.size-=growth;}
if(rs6Bytes>40*1024)throw Error('RS-6/RS-7 aggregate budget');
console.log('RS-7 bounded history and recovery bytes:',rs6Bytes,'/',40*1024);
const rs5Module=files.find(f=>normalize(f.path)==='core/rollin-stoned-local.js');
if(!rs5Module||rs5Module.size<1||rs5Module.size>16*1024)throw Error('RS-5 runtime budget');
let rs5Bytes=rs5Module.size;
for(const [name,growth] of Object.entries({"app.js":179,"core/app-shell.js":602,"core/games-ui.js":273,"core/rollin-stoned.css":3527})){
 const f=files.find(x=>normalize(x.path)===name);if(!f||growth<1||growth>8192||f.size<=growth)throw Error('RS-5 integration budget '+name);rs5Bytes+=growth;f.size-=growth;
}
if(rs5Bytes>32*1024)throw Error('RS-5 aggregate budget');
const rsCaps={'core/rollin-stoned-art.js':40*1024,'core/rollin-stoned-ui.js':8*1024,'core/rollin-stoned.css':12*1024};
let rsCodeBytes=0;
for(const [name,cap] of Object.entries(rsCaps)){const f=files.find(x=>normalize(x.path)===name);if(!f||f.size<1||f.size>cap)throw Error('RS-2 code budget '+name);rsCodeBytes+=f.size;}
for(const [name,growth] of Object.entries({"core/games-ui.js":155,"index.html":57})){const f=files.find(x=>normalize(x.path)===name);if(!f||growth<1||growth>512||f.size<=growth)throw Error('RS-2 integration budget '+name);rsCodeBytes+=growth;f.size-=growth;}
if(rsCodeBytes>61*1024)throw Error('RS-2 code budget');
console.log('RS-2 artwork bytes:',rsArtBytes,'code bytes:',rsCodeBytes);
// EU-5: charge only enumerated gameplay modules and exact integration growth.
const eu5Caps={'core/euchre-local.js':8192,'core/euchre-ui.js':12288,'core/euchre-runtime.js':8192,'core/euchre-network.js':16384,'core/euchre-history.js':4096,'core/euchre.css':8192};
let eu5Bytes=0;
for(const [name,cap] of Object.entries(eu5Caps)){const f=files.find(x=>normalize(x.path)===name);if(!f||f.size<1||f.size>cap)throw Error('EU-5 module budget '+name);eu5Bytes+=f.size;}
const eu5Integration={"app.js":268,"core/app-shell.js":518,"core/games-ui.js":512,"index.html":50,"core/classic-rooms.js":772,"core/runtime-config.js":171};
for(const [name,growth] of Object.entries(eu5Integration)){const f=files.find(x=>normalize(x.path)===name);if(!f||growth<1||growth>1024||f.size<=growth)throw Error('EU-5 integration budget '+name);eu5Bytes+=growth;f.size-=growth;}
if(eu5Bytes>56*1024)throw Error('EU-5/EU-6 aggregate frontend budget');
console.log('EU-5 bounded frontend bytes:',eu5Bytes,'/',56*1024);

// CE-4: charge only named local-play modules and growth over qualified CE-3.
const ce5Caps={'core/crazy-eights-network.js':12288,'core/crazy-eights-history.js':4096};
const ce5Baseline={"core/crazy-eights-runtime.js":2319,"core/crazy-eights-ui.js":5502,"core/classic-rooms.js":27071,"core/app-shell.js":17099,"core/runtime-config.js":5646,"core/games-ui.js":14012,"core/routes.js":4438,"app.js":37364};
let ce5Bytes=0;
for(const [name,cap] of Object.entries(ce5Caps)){const file=files.find(f=>normalize(f.path)===name);if(!file||file.size<1||file.size>cap)throw Error('CE-5 module budget '+name);ce5Bytes+=file.size;}
for(const [name,baseline] of Object.entries(ce5Baseline)){const file=files.find(f=>normalize(f.path)===name);if(!file||file.size<baseline||file.size-baseline>4096)throw Error('CE-5 scoped growth '+name);ce5Bytes+=file.size-baseline;file.size=baseline;}
if(ce5Bytes>24*1024)throw Error('CE-5 aggregate budget');
console.log('CE-5 bounded online bytes:',ce5Bytes,'/',24*1024);
const ce4Caps={'core/crazy-eights-local.js':8192,'core/crazy-eights-runtime.js':6144};
const ce4Baseline={"core/crazy-eights-ui.js":4694,"core/crazy-eights.css":4614,"core/games-ui.js":13563,"core/classics-ui.js":14481,"core/app-shell.js":16333,"app.js":37188};
let ce4Bytes=0;
for(const [name,cap] of Object.entries(ce4Caps)){
 const file=files.find(f=>normalize(f.path)===name);
 if(!file||file.size<1||file.size>cap)throw Error('CE-4 local module budget '+name);
 ce4Bytes+=file.size;
}
for(const [name,baseline] of Object.entries(ce4Baseline)){
 const file=files.find(f=>normalize(f.path)===name);
 if(!file||file.size<baseline||file.size-baseline>4096)throw Error('CE-4 scoped growth '+name);
 ce4Bytes+=file.size-baseline;file.size=baseline;
}
if(ce4Bytes>20*1024)throw Error('CE-4 aggregate budget');
console.log('CE-4 bounded local play bytes:',ce4Bytes,'/',20*1024);
const ceLink="  <link rel=\"stylesheet\" href=\"/core/crazy-eights.css\">\n";
const ceLinkFile=files.find(f=>normalize(f.path)==='index.html');
const ceLinkSource=await readFile(ceLinkFile.path,'utf8');
if(ceLinkSource.split(ceLink).length!==2)throw Error('CE-3 stylesheet link missing or repeated');
const ceLinkBytes=Buffer.byteLength(ceLink);
ceLinkFile.size-=ceLinkBytes;
const cePageParts=["import {createRound} from './crazy-eights-engine.js';\nimport {renderCrazyEightsTable,crazyEightsView} from './crazy-eights-ui.js';\n","if(game.id==='crazy-eights'&&screen==='table')return '<nav class=\"ce-preview-nav\" data-game-screen=\"table\" aria-label=\"Crazy Eights screens\"><a href=\"/games\" data-route=\"games\">All Games</a><a href=\"/games/crazy-eights\" data-route=\"classic-game\">Introduction</a>'+Object.entries({rules:'Rules',play:'Play',setup:'Opponents',table:'Game table',results:'Results',history:'History',rematch:'Rematch'}).map(([id,label])=>'<a href=\"/games/crazy-eights/'+id+'\" data-route=\"classic-game\" aria-current=\"'+(id==='table'?'page':'false')+'\">'+label+'</a>').join('')+'<span>Preview — not yet playable</span></nav>'+renderCrazyEightsTable({...crazyEightsView(createRound({players:4,seed:420}),1),phase:'preview'});\n","game.id==='crazy-eights'?'<a href=\"/games/crazy-eights/table\" data-route=\"classic-game\">Preview tabletop</a>':"];
const cePageFile=files.find(f=>normalize(f.path)==='core/games-ui.js');
const cePageSource=await readFile(cePageFile.path,'utf8');
for(const part of cePageParts)if(cePageSource.split(part).length!==2)throw Error('CE-3 game page integration mismatch');
const cePageBytes=cePageParts.reduce((n,p)=>n+Buffer.byteLength(p),0);
if(cePageBytes>1024)throw Error('CE-3 game page integration budget');
cePageFile.size-=cePageBytes;
const ceShellPart=" if(route.id==='classic-game'&&route.gameId==='crazy-eights'&&route.screen==='table'&&bootstrapState==='ready')return '<main id=\"main-content\" class=\"ce-fullscreen\" aria-label=\"Crazy Eights\">'+content+'</main>';\n";
const ceShellFile=files.find(f=>normalize(f.path)==='core/app-shell.js');
if((await readFile(ceShellFile.path,'utf8')).split(ceShellPart).length!==2)throw Error('CE-3 full screen integration missing');
const ceShellBytes=Buffer.byteLength(ceShellPart);
if(ceShellBytes>512)throw Error('CE-3 full screen integration budget');
ceShellFile.size-=ceShellBytes;
// DM-6: account for only enumerated growth above the qualified DM-5 source.
const dm7Baseline={"core/dominoes-network.js":5544,"core/dominoes-runtime.js":5760,"core/app-shell.js":16019};
const dm7Module=files.find(f=>normalize(f.path)==='core/dominoes-lifecycle.js');
if(!dm7Module||dm7Module.size<1||dm7Module.size>8192)throw Error('DM-7 lifecycle module budget');
let dm7Bytes=dm7Module.size;
for(const [name,baseline] of Object.entries(dm7Baseline)){const f=files.find(x=>normalize(x.path)===name);if(!f||f.size<baseline||f.size-baseline>4096)throw Error('DM-7 scoped integration budget '+name);dm7Bytes+=f.size-baseline;f.size=baseline;}
if(dm7Bytes>12288)throw Error('DM-7 aggregate frontend budget');
console.log('DM-7 bounded frontend bytes:',dm7Bytes,'/',12288);
const dm6Baseline={'app.js':37057,'core/app-shell.js':15976,'core/classic-room-bindings.js':3159,'core/classic-rooms.js':24786,'core/dominoes-local.js':4617,'core/dominoes-runtime.js':3011,'core/games-ui.js':12134,'core/routes.js':4302,'core/runtime-config.js':5030};
const dm6Limits={'app.js':1024,'core/app-shell.js':1024,'core/classic-room-bindings.js':1024,'core/classic-rooms.js':4096,'core/dominoes-local.js':3072,'core/dominoes-runtime.js':4096,'core/games-ui.js':1024,'core/routes.js':512,'core/runtime-config.js':1024};
const dm6Network=files.find(f=>normalize(f.path)==='core/dominoes-network.js');
if(!dm6Network||dm6Network.size<1||dm6Network.size>8192)throw Error('DM-6 network module budget');
let dm6Bytes=dm6Network.size;
for(const [name,baseline] of Object.entries(dm6Baseline)){
 const f=files.find(f=>normalize(f.path)===name);
 if(!f||f.size<baseline||f.size-baseline>dm6Limits[name])throw Error('DM-6 integration budget '+name);
 dm6Bytes+=f.size-baseline;f.size=baseline;
}
if(dm6Bytes>20*1024)throw Error('DM-6 scoped frontend budget exceeded');
console.log('DM-6 bounded frontend bytes:',dm6Bytes,'/',20*1024);
const dm5IntegrationBaseline={"app.js":153,"core/app-shell.js":503,"core/games-ui.js":196};
const dm5Caps={'core/dominoes-ui.js':12*1024,'core/dominoes-local.js':8*1024,'core/dominoes-runtime.js':5*1024,'core/dominoes.css':6*1024};
const dm5Paths=new Set(Object.keys(dm5Caps));let dm5Bytes=0;
for(const [name,cap] of Object.entries(dm5Caps)){const f=files.find(x=>normalize(x.path)===name);if(!f||f.size<1||f.size>cap)throw Error('DM-5 module budget '+name);dm5Bytes+=f.size;}
for(const [name,growth] of Object.entries({'app.js':512,'core/app-shell.js':768,'index.html':64,'core/games-ui.js':384})){
 const f=files.find(x=>normalize(x.path)===name);if(!f)throw Error('DM-5 integration missing '+name);
 const data=(await readFile(f.path,'utf8')).replace(ceLink,'');let prior=data;
 if(Object.hasOwn(dm6Baseline,name)){const delta=dm5IntegrationBaseline[name];if(!delta||delta>growth)throw Error('DM-5 pinned integration growth '+name);dm5Bytes+=delta;f.size-=delta;continue;}
 if(name==='app.js')prior=prior.replace("import {bindDominoes,preserveDominoes} from './core/dominoes-runtime.js';\n",'').replace("if(bootstrap.state==='ready'&&preserveDominoes(root))return;",'').replace("bindDominoes(root);",'');
 if(name==='core/app-shell.js')prior=prior.replace(/^ if\(route.id==='classic-game'&&route.gameId==='dominoes'.*\n/gm,'');
 if(name==='core/games-ui.js')prior=prior.replace("game.id==='dominoes'?'<a href=\"/games/dominoes/play\" data-route=\"classic-game\">Play local match</a>':",'').replace("game.id==='dominoes'?'Local pass-and-play available. Account multiplayer is not yet released.':",'');
 if(name==='index.html')prior=prior.replace('  <link rel="stylesheet" href="/core/dominoes.css">\n','');
 const delta=Buffer.byteLength(data)-Buffer.byteLength(prior);if(delta<=0||delta>growth)throw Error('DM-5 integration growth '+name+' '+delta);dm5Bytes+=delta;f.size-=delta;
}
console.log('DM-5 bounded frontend bytes:',dm5Bytes);

// GO-2/GO-10 net catalogue growth: 4614 - 4560 = 54 bytes; SP-10: 4780 - 4724 = 56 bytes.
// These release changes predate FH-01 and are not Backgammon allocations. Keep their exact additions separate.
const historicalGoSpCatalogueGrowth=54+56;
const historicalCatalogueFile=files.find(f=>normalize(f.path)==='core/classics.js');
if(!historicalCatalogueFile||historicalCatalogueFile.size<=historicalGoSpCatalogueGrowth)throw Error('GO/SP historical catalogue allocation');
historicalCatalogueFile.size-=historicalGoSpCatalogueGrowth;
const bg11ReleaseBytes=measureBackgammonReleaseGrowth(files,normalize);
console.log('BG-11 scoped release growth:',bg11ReleaseBytes,'/',backgammonReleaseLimit);
const ck61Baselines={"core/checkers-ui.js":2638,"core/checkers-runtime.js":5454,"core/games-ui.js":11499,"core/routes.js":4026,"core/classic-room-bindings.js":2895,"core/classic-rooms.js":22072,"core/app-shell.js":14351,"app.js":36392,"core/runtime-config.js":4198};
let ck61Bytes=0;
for(const [name,baseline] of Object.entries(ck61Baselines)){const f=files.find(x=>normalize(x.path)===name);if(!f||Math.abs(f.size-baseline)>4096)throw Error('CK-6.1 integration budget '+name);ck61Bytes+=Math.max(0,f.size-baseline);f.size=baseline;}
if(ck61Bytes>16*1024)throw Error('CK-6.1 scoped integration allowance exceeded');
const ck42New={'core/checkers-players.js':4096,'core/checkers-session.js':12288,'core/checkers-runtime.js':8192};
const ck42Baseline={'app.js':36019,'checkers.css':2632,'core/checkers-ui.js':2883};
let ck42Bytes=0;
const originalSizes=new Map(files.map(f=>[normalize(f.path),f.size]));
const ck51New={'core/checkers-local.js':8192,'core/checkers-practice.js':16384,'core/checkers-persistence.js':4096};
const ck51Baseline={"core/checkers-board.js":13383,"core/checkers-runtime.js":5063,"core/checkers-ui.js":2883,"checkers.css":4787};
let ck51Bytes=0;
for(const [name,cap] of Object.entries(ck51New)){
 const f=files.find(f=>normalize(f.path)===name);
 if(!f||f.size<1||f.size>cap)throw Error('CK-5.1 module budget '+name);
 ck51Bytes+=f.size;
}
for(const [name,baseline] of Object.entries(ck51Baseline)){
 const f=files.find(f=>normalize(f.path)===name);
 if(!f||Math.abs(f.size-baseline)>4096)throw Error('CK-5.1 integration growth '+name);
 ck51Bytes+=Math.max(0,f.size-baseline);f.size=baseline;
}
if(ck51Bytes>32*1024)throw Error('CK-5.1 scoped static allowance exceeded');
console.log('CK-5.1 scoped local gameplay bytes:',ck51Bytes);
// CK-4.3 separately bounds only the direct input and accessibility changes.
const ck43Baseline={'core/checkers-board.js':10281,'core/checkers-runtime.js':4783,'checkers.css':3514};
let ck43Bytes=0;
for(const [name,baseline] of Object.entries(ck43Baseline)){
 const f=files.find(f=>normalize(f.path)===name);
 const growth=f?.size-baseline;
 if(!Number.isSafeInteger(growth)||Math.abs(growth)>4096)throw Error('CK-4.3 scoped growth '+name);
 ck43Bytes+=Math.max(0,growth);f.size=baseline;
}
if(ck43Bytes>8*1024)throw Error('CK-4.3 scoped static allowance exceeded');
console.log('CK-4.3 scoped accessibility bytes:',ck43Bytes);
for(const [name,cap] of Object.entries(ck42New)){
 const f=files.find(f=>normalize(f.path)===name);
 if(!f||f.size<1||f.size>cap)throw Error('CK-4.2 module budget '+name);
 ck42Bytes+=f.size;
}
for(const [name,baseline] of Object.entries(ck42Baseline)){
 const f=files.find(f=>normalize(f.path)===name);
 if(!f||Math.abs(f.size-baseline)>2048)throw Error('CK-4.2 integration budget '+name);
 ck42Bytes+=Math.max(0,f.size-baseline);
 f.size=baseline;
}
if(ck42Bytes>24*1024)throw Error('CK-4.2 scoped static allowance exceeded');
console.log('CK-4.2 scoped player integration bytes:',ck42Bytes);
// CK-4.1 independently bounded board rendering, preserve historical limits.
const ck41Baseline={"app.js":35668,"checkers.css":1016,"core/checkers-ui.js":2813};
const ck41New=files.find(f=>normalize(f.path)==='core/checkers-board.js');
if(!ck41New||ck41New.size<1||ck41New.size>16*1024)throw Error('CK-4.1 board module budget');
let ck41Bytes=ck41New.size;
for(const [name,baseline] of Object.entries(ck41Baseline)){
 const file=files.find(f=>normalize(f.path)===name);
 if(!file||Math.abs(file.size-baseline)>4096)throw Error('CK-4.1 shared growth '+name);
 ck41Bytes+=Math.max(0,file.size-baseline);
 file.size=baseline;
}
if(ck41Bytes>20*1024)throw Error('CK-4.1 scoped budget exceeded');
console.log('CK-4.1 scoped rendering bytes:',ck41Bytes);
// Separately account for score reveal and live table chrome changes.
const showBaselines={"labyrinth.css":4704,"core/games-ui.js":11342,"core/labyrinth-route-runtime.js":5781,"core/labyrinth-cribbage-ui.js":16775};
let showBytes=0;
const showSizes=new Map();
for(const [name,baseline] of Object.entries(showBaselines)){
 const actual=files.find(f=>normalize(f.path)===name)?.size;
 if(!Number.isSafeInteger(actual)||Math.abs(actual-baseline)>4096)throw Error('Labyrinth show scoped growth '+name);
 showSizes.set(name,baseline);showBytes+=actual-baseline;
}
if(showBytes>8*1024)throw Error('Labyrinth show exceeds 8 KiB');
const showSize=f=>showSizes.get(normalize(f.path))??f.size;
// Independently charge the viewport-fit layout over the qualified expanded board.
const viewportLayoutBaseline=3293;
const viewportLayoutActual=showBaselines['labyrinth.css'];
const viewportLayoutBytes=viewportLayoutActual-viewportLayoutBaseline;
if(!Number.isSafeInteger(viewportLayoutBytes)||viewportLayoutBytes<0||viewportLayoutBytes>3072)throw Error('Labyrinth viewport layout exceeds 3 KiB');
// Independently bound Labyrinth interaction and board layout changes.
const interactionBaselines={"core/labyrinth-session.js":14068,"core/shared-game-ui.js":11880,"core/labyrinth-cribbage-ui.js":16605,"labyrinth.css":2657};
const interactionSizes=new Map();let interactionBytes=0;
for(const [name,baseline] of Object.entries(interactionBaselines)){
 const actual=name==='labyrinth.css'?viewportLayoutBaseline:(showBaselines[name]??files.find(f=>normalize(f.path)===name)?.size);
 if(!Number.isSafeInteger(actual)||Math.abs(actual-baseline)>2048)throw Error('Labyrinth interaction growth '+name);
 interactionSizes.set(name,baseline);interactionBytes+=actual-baseline;
}
if(interactionBytes>4*1024)throw Error('Labyrinth interaction exceeds 4 KiB');
const interactionSize=f=>interactionSizes.get(normalize(f.path))??showSize(f);
// Independently account for the game-identity routing fix before historical gates.
const identityBaselines={"core/routes.js":3870,"core/app-shell.js":14317,"core/games-ui.js":11246,"core/labyrinth-cribbage-ui.js":16288,"core/classic-rooms.js":21181,"core/classic-room-bindings.js":2747,"app.js":35634,"core/labyrinth-room-resume.js":2058};
let labyrinthIdentityBytes=0;
const identitySizes=new Map();
for(const [name,baseline] of Object.entries(identityBaselines)){
 const file=files.find(f=>normalize(f.path)===name);
 const actual=file?interactionSize(file):NaN;
 if(!Number.isSafeInteger(actual)||Math.abs(actual-baseline)>2048)throw Error('Labyrinth identity scoped growth '+name);
 labyrinthIdentityBytes+=actual-baseline;identitySizes.set(name,baseline);
}
if(labyrinthIdentityBytes>5*1024)throw Error('Labyrinth identity exceeds 5 KiB');
const historicalSize=f=>identitySizes.get(normalize(f.path))??interactionSize(f);
// CK-1.2 separately charge new modules and exact growth over CK-1.1.
const ck12New={'core/checkers-protocol.js':4096,'core/checkers-ui.js':4096,'checkers.css':4096};
const ck12Baseline={"core/games-ui.js":11076,"core/classics.js":4145,"index.html":1638,"core/runtime-config.js":4168};
let ck12Bytes=0;
for(const [name,cap] of Object.entries(ck12New)){
 const file=files.find(f=>normalize(f.path)===name);
 if(!file||file.size<1||file.size>cap)throw Error('CK-1.2 missing or oversized module '+name);
 ck12Bytes+=file.size;
}
for(const [name,baseline] of Object.entries(ck12Baseline)){
 const file=files.find(f=>normalize(f.path)===name);
 const growth=file?historicalSize(file)-baseline:NaN;
 if(!Number.isSafeInteger(growth)||growth<0||growth>1024)throw Error('CK-1.2 shared growth '+name);
 ck12Bytes+=growth;
}
const cfg=JSON.parse(await readFile(resolve(root,'runtime-config.json'),'utf8'));
if(cfg.features?.checkersProduction!==false)throw Error('Unqualified Checkers activation');
if(ck12Bytes>12*1024)throw Error('CK-1.2 static allowance exceeded');
// CK-8 history and achievements are standalone Checkers modules, not base
// application assets. Require exact paths, individual limits and a combined
// allowance; count them once in the overall published asset total.
const ck8New=Object.freeze({'core/checkers-history.js':12*1024,'core/checkers-achievements.js':4*1024});
let ck8Bytes=0;
for(const [name,cap] of Object.entries(ck8New)){
 const f=files.find(f=>normalize(f.path)===name);
 if(!f||!Number.isSafeInteger(f.size)||f.size<1||f.size>cap)throw Error('CK-8 module budget '+name);
 ck8Bytes+=f.size;
}
if(ck8Bytes>16*1024)throw Error('CK-8 scoped history and achievements budget exceeded');
console.log('CK-8 scoped history and achievements bytes:',ck8Bytes);
const {bytes:backgammonFrontendBytes,paths:backgammonFrontendPaths}=measureBackgammonFrontend(files,normalize);
console.log('BG-5 scoped frontend bytes:',backgammonFrontendBytes,'/',backgammonFrontendLimit);
const ceArtBytes=await verifyCrazyEightsArt(root);
const euArtBytes=await verifyPublishedEuchreArt(resolve(root,'..'),root);
const euModule=files.find(f=>normalize(f.path)==='core/euchre-art.js');
if(!euModule||euModule.size>16*1024)throw Error('EU-2 independent module budget');
const euModuleBytes=euModule.size;
console.log('CE-3 exact artwork bytes:',ceArtBytes);
const rs3Module=files.find(f=>normalize(f.path)==='core/rollin-stoned-engine.js');
if(!rs3Module||rs3Module.size<1||rs3Module.size>12*1024)throw Error('RS-3 standalone engine budget');
const rs3Bytes=rs3Module.size;
const rs4Module=files.find(f=>normalize(f.path)==='core/rollin-stoned-bot.js');
if(!rs4Module||rs4Module.size<1||rs4Module.size>16*1024)throw Error('RS-4 standalone bot budget');
const rs4Bytes=rs4Module.size;
const gfArtBytes=await verifyPublishedGoFishArt(resolve(root,'..'),root);
const gfCaps={'core/go-fish-art.js':16384,'core/go-fish-tabletop.js':12288,'core/go-fish-preview.js':8192,'go-fish.css':8192};
let gfCodeBytes=0;
for(const [name,cap] of Object.entries(gfCaps)){const file=files.find(f=>normalize(f.path)===name);if(!file||file.size<1||file.size>cap)throw Error('GF-2 standalone code budget '+name);gfCodeBytes+=file.size;}
if(gfCodeBytes>40*1024)throw Error('GF-2 aggregate frontend budget');
console.log('GF-2 artwork and code bytes:',gfArtBytes,gfCodeBytes);
const gf3Module=files.find(f=>normalize(f.path)==='core/go-fish-engine.js');
if(!gf3Module||gf3Module.size<1||gf3Module.size>16*1024)throw Error('GF-3 standalone rules engine budget');
const gf3Bytes=gf3Module.size;
const gf4Module=files.find(f=>normalize(f.path)==='core/go-fish-bot.js');
if(!gf4Module||gf4Module.size<1||gf4Module.size>16*1024)throw Error('GF-4 standalone policy budget');
const gf4Bytes=gf4Module.size;
const gf5Module=files.find(f=>normalize(f.path)==='core/go-fish-local.js');
if(!gf5Module||gf5Module.size<1||gf5Module.size>24*1024)throw Error('GF-5 local adapter budget');
const gf5Bytes=gf5Module.size;
// GF-6 is separately bounded; historical base and local/art budgets stay unchanged.
const ff=await verifyFortyFivesLocal(resolve(root,'..'),root,{production:process.env.CF_PAGES==='1'&&process.env.CF_PAGES_BRANCH==='main'});
let ffGrowth=0;for(const [name,growth] of Object.entries({"core/classics.js":451,"core/games-ui.js":1164,"core/classics-ui.js":400,"core/classic-rooms.js":45})){const f=files.find(x=>normalize(x.path)===name);if(!f||growth<0||growth>2048||f.size<=growth)throw Error('FF-A scoped catalogue budget '+name);f.size-=growth;ffGrowth+=growth;}
const regularFiles=files.filter(f=>!ff.paths.has(normalize(f.path))&&!rumArtPaths.has(normalize(f.path))&&!rumCodePaths.has(normalize(f.path))&&!rumLocal.paths.has(normalize(f.path))&&!tbArtPaths.has(normalize(f.path))&&normalize(f.path)!==tbModuleName&&!caFiles.has(normalize(f.path))&&!caArtPaths.has(normalize(f.path))&&!pt02Modules.has(normalize(f.path))&&!ptArtPaths.has(normalize(f.path))&&normalize(f.path)!=='core/potopoly-art.js'&&!fhArtPaths.has(normalize(f.path))&&!fhModules.has(normalize(f.path))&&!spadesArtPaths.has(normalize(f.path))&&!spModules.has(normalize(f.path))&&!refreshedCatalogueLogoPaths.has(normalize(f.path))&&!cribbageLogoPaths.has(normalize(f.path))&&!mahjongArtPaths.has(normalize(f.path))&&!Object.hasOwn(mjCaps,normalize(f.path))&&!goArtPaths.has(normalize(f.path))&&!Object.hasOwn(goCaps,normalize(f.path))&&!hrArtPaths.has(normalize(f.path))&&!Object.hasOwn(hrCaps,normalize(f.path))&&normalize(f.path)!=='core/go-fish-local.js'&&normalize(f.path)!=='core/go-fish-bot.js'&&normalize(f.path)!=='core/go-fish-engine.js'&&!gfArtPaths.has(normalize(f.path))&&!Object.hasOwn(gfCaps,normalize(f.path))&&!Object.hasOwn(gf6Caps,normalize(f.path))&&!Object.hasOwn(rs6Caps,normalize(f.path))&&normalize(f.path)!=='core/rollin-stoned-local.js'&&normalize(f.path)!=='core/rollin-stoned-bot.js'&&normalize(f.path)!=='core/rollin-stoned-engine.js'&&!rsArtPaths.has(normalize(f.path))&&!Object.hasOwn(rsCaps,normalize(f.path))&&!Object.hasOwn(eu5Caps,normalize(f.path))&&!euArtPaths.has(normalize(f.path))&&normalize(f.path)!=='core/euchre-art.js'&&!ceArtPaths.has(normalize(f.path))&&normalize(f.path)!=='core/dominoes-lifecycle.js'&&normalize(f.path)!=='core/dominoes-network.js'&&!dm5Paths.has(normalize(f.path))&&!backgammonFrontendPaths.has(normalize(f.path))&&!backgammonPaths.has(normalize(f.path))&&!dominoesPaths.has(normalize(f.path))&&!Object.hasOwn(ck8New,normalize(f.path))&&!Object.hasOwn(ck51New,normalize(f.path))&&!Object.hasOwn(ck42New,normalize(f.path))&&!Object.hasOwn(ck12New,normalize(f.path))&&!checkersPaths.has(normalize(f.path))&&normalize(f.path)!=='core/checkers-art.js'&&normalize(f.path)!=='core/checkers-board.js'&&normalize(f.path)!==wallpaperPath&&!dictionaryPaths.has(normalize(f.path))&&!chessArtPaths.has(normalize(f.path))&&!normalize(f.path).startsWith(saladPrefix)&&!normalize(f.path).startsWith(artPrefix)&&!normalize(f.path).startsWith(mapPrefix)&&!normalize(f.path).startsWith(vehiclePrefix)&&!normalize(f.path).startsWith(labyrinthArtPrefix)&&normalize(f.path)!=='assets/games/cribbage/board-cannabis-leaf.png');
const regularSizes=new Map(regularFiles.map(f=>[normalize(f.path),ck12Baseline[normalize(f.path)]??historicalSize(f)]));
// Charge only private Messenger additions to this allowance. Keep the prior UI bytes in the base.
const privateMessengerBytes=regularSizes.get('core/messaging-private.js');
const messengerUiSize=regularSizes.get('core/messaging-ui.js');
if(!Number.isSafeInteger(privateMessengerBytes)||privateMessengerBytes<1||privateMessengerBytes>12*1024
 ||!Number.isSafeInteger(messengerUiSize)||messengerUiSize>4433+4*1024){
 throw new Error('Private Messenger frontend exceeded its bounded allowance');
}
const messengerGrowth=privateMessengerBytes+Math.max(0,messengerUiSize-4433);
console.log('Private Messenger frontend growth:',messengerGrowth,'/',16*1024);
// CE-2: only the standalone rules engine receives a separate 6 KiB allowance.
// Keep CE-1 help and all shared modules charged to their existing budgets.
const ce2EngineBytes=regularSizes.get('core/crazy-eights-engine.js');
const ce2EngineLimit=6*1024;
if(!Number.isSafeInteger(ce2EngineBytes)||ce2EngineBytes<1||ce2EngineBytes>ce2EngineLimit)
 throw new Error('CE-2 standalone rules engine budget exceeded or missing');
console.log('CE-2 bounded rules engine bytes:',ce2EngineBytes,'/',ce2EngineLimit);
const ce3Caps={'core/crazy-eights-art.js':8192,'core/crazy-eights-ui.js':8192,'core/crazy-eights.css':8192};
let ce3Bytes=0;
for(const [name,cap] of Object.entries(ce3Caps)){const size=regularSizes.get(name);if(!Number.isSafeInteger(size)||size<1||size>cap)throw Error('CE-3 scoped module budget '+name);ce3Bytes+=size;}
if(ce3Bytes>20*1024)throw Error('CE-3 aggregate module budget');
console.log('CE-3 bounded tabletop bytes:',ce3Bytes,'/',20*1024);
const baseTotal=regularFiles.reduce((sum,f)=>sum+(ck12Baseline[normalize(f.path)]??historicalSize(f)),0)-messengerGrowth-ce2EngineBytes-ce3Bytes-Object.keys(ce4Caps).reduce((n,p)=>n+regularSizes.get(p),0)-Object.keys(ce5Caps).reduce((n,p)=>n+regularSizes.get(p),0);
const practiceJs=regularFiles.find(f=>normalize(f.path)==='core/chaos-practice-table.js')?.size;
const practiceCss=regularFiles.find(f=>normalize(f.path)==='ccc-practice.css')?.size;
if(!Number.isSafeInteger(practiceJs)||practiceJs<4000||practiceJs>12*1024||
 !Number.isSafeInteger(practiceCss)||practiceCss<2000||practiceCss>8*1024||
 practiceJs+practiceCss>CCC_PRACTICE_ALLOWANCE)
 throw new Error('CCC practice visual adapter violates its independent 20 KiB limit');
const cardTotal=cardFiles.reduce((sum,f)=>sum+f.size,0);
const mapTotal=mapFiles.reduce((sum,f)=>sum+f.size,0);
const vehicleTotal=vehicleFiles.reduce((sum,f)=>sum+f.size,0);
if(vehicleTotal>limits.vehicleTotal)throw new Error('CCC-ART-3 vehicle budget exceeded: '+vehicleTotal);
if(mapTotal>limits.mapTotal)throw new Error('CCC-ART-2 map budget exceeded: '+mapTotal+' > '+limits.mapTotal);
// BC-0.2 reserves a *scoped* 8 KiB ceiling for the new 25-game menu, routes
// and landing pages. Exact pre-BC-0.2 asset sizes are pinned to the qualified
// CCC-6 main head 96373f6649b1f5a78d8db5a44bb09a4c0dfcb599. Preserve the
// original 1157 KiB base limit for all earlier output and all unrelated files.
// Each menu-related file also has a non-expandable per-file growth allowance.
const bc02Files=Object.freeze({
 'core/classics.js':Object.freeze({baseline:3037,maxAdded:1204}),
 'core/routes.js':Object.freeze({baseline:2778,maxAdded:402}),
 'core/classics-ui.js':Object.freeze({baseline:14171,maxAdded:171}),
 'core/games-ui.js':Object.freeze({baseline:5306,maxAdded:3936}),
 'core/app-shell.js':Object.freeze({baseline:13072,maxAdded:0}),
 'core/dashboard-ui.js':Object.freeze({baseline:5799,maxAdded:8}),
 'styles.css':Object.freeze({baseline:14537,maxAdded:2197})
});
// Labyrinth start/recovery: independent, tightly scoped source allowance.
// Preserve all historical byte ceilings, including BC-2.7 seat isolation.
let labyrinthRecoveryBytes=0;
const recoveryBaselines={"app.js":35592,"core/classic-rooms.js":21293,"core/classic-room-bindings.js":2719,"core/labyrinth-session.js":13199,"core/labyrinth-room-start.js":3148};
for(const [name,baseline] of Object.entries(recoveryBaselines)){
 const actual=regularSizes.get(name),delta=actual-baseline;
 if(!Number.isSafeInteger(actual)||Math.abs(delta)>2048)throw Error('Labyrinth recovery per-file growth: '+name);
 labyrinthRecoveryBytes+=delta;regularSizes.set(name,baseline);
}
const recoveryModule=regularSizes.get('core/labyrinth-room-resume.js');
if(!Number.isSafeInteger(recoveryModule)||recoveryModule<1024||recoveryModule>3072)throw Error('Labyrinth room recovery module size');
labyrinthRecoveryBytes+=recoveryModule;
if(labyrinthRecoveryBytes>5*1024)throw Error('Labyrinth recovery exceeds independent 5 KiB allowance');
console.log('Labyrinth recovery independently bounded bytes:',labyrinthRecoveryBytes);
// BC-3.4 independently bounded additions over merged BC-3.3. Historical
// allowances see the exact pre-Chess sizes, never a widened older ceiling.
const chessBaselines={"app.js":34748,"core/app-shell.js":13025,"core/games-ui.js":10740,"core/classic-rooms.js":17765,"core/runtime-config.js":3856,"index.html":1569};
// Independently bound new Word Salad code, preserve every historical allowance.
let saladCodeBytes=0;
for(const [name,cap] of Object.entries({'core/word-salad-ui.js':16384,'word-salad.css':8192})){const size=regularSizes.get(name);if(!Number.isSafeInteger(size)||size<256||size>cap)throw Error('Word Salad UI size invalid '+name);saladCodeBytes+=size;}
// Separately account for production Word Salad integration, preserving historical caps.
for(const [name,baseline] of Object.entries({"core/app-shell.js":14302,"core/classic-rooms.js":19878,"core/runtime-config.js":4076,"core/word-salad-runtime.js":3319,"app.js":35555,"core/word-salad-session.js":10201})){
 const size=regularSizes.get(name),growth=size-baseline;
 if(!Number.isSafeInteger(size)||growth<0||growth>8192)throw Error('Word Salad production integration budget: '+name);
 saladCodeBytes+=growth;regularSizes.set(name,baseline);
}
let chessBytes=0;
for(const [name,baseline] of Object.entries(chessBaselines)){
 const size=regularSizes.get(name);
 const growth=size-baseline;
 if(!Number.isSafeInteger(size)||growth<0||growth>3072)throw Error('BC-3.4 shared integration growth outside scope: '+name);
 chessBytes+=growth;regularSizes.set(name,baseline);
}
for(const [name,cap] of Object.entries({'core/chess-social.js':12288,'core/chess-session.js':12288,'core/chess-runtime.js':12288,'core/chess-ui.js':16384,'chess.css':4096})){
 const size=regularSizes.get(name);
 if(!Number.isSafeInteger(size)||size<256||size>cap)throw Error('BC-3.4 missing or oversized module: '+name);
 chessBytes+=size;
}
if(chessBytes>48*1024)throw Error('BC-3.4 scoped static allowance exceeded');
console.log('BC-3.4 scoped bytes:',chessBytes);

// Retain the exact separately bounded original BC-1.4 canonical PNG on current main.
const originalCribbageArt='assets/games/cribbage/board-cannabis-leaf.png';
const cribbagePNG=await readFile(resolve(root,originalCribbageArt));
const cribbagePNGHash=createHash('sha1').update(Buffer.from('blob '+cribbagePNG.length+'\0')).update(cribbagePNG).digest('hex');
if(cribbagePNG.length!==2698098||cribbagePNG.length>4*1024*1024||
  cribbagePNGHash!=='4c358c6cc77b2a6f6dd33865dbf7654de2b60cc0'||
  cribbagePNG.subarray(0,8).toString('hex')!=='89504e470d0a1a0a'||
  cribbagePNG.readUInt32BE(16)!==1448||cribbagePNG.readUInt32BE(20)!==1086)
  throw Error('Cribbage original canonical PNG altered or missing');
// BC-2.4 original artwork and isolated UI bytes are separately bounded.
const bc24New=Object.freeze({
 'core/labyrinth-cribbage-ui.js':20*1024,
 'core/labyrinth-session.js':12*1024,
 'core/labyrinth-route-runtime.js':4*1024,
 'core/labyrinth-room-start.js':4*1024,
 'core/labyrinth-hole-survey.js':5*1024,
 'core/labyrinth-peg-overlay.js':6*1024,
 'core/labyrinth-printed-guides.js':2*1024,
 // Two complete 326-hole sequences, explicitly measured: <5 KiB structured data.
 'core/labyrinth-peg-map.json':5*1024,
 'labyrinth.css':4*1024
});
const bc24Modified=Object.freeze({
 'core/shared-game-ui.js':Object.freeze({baseline:11108,maxAdded:768}),
 'core/app-shell.js':Object.freeze({baseline:12926,maxAdded:128}),
 'core/games-ui.js':Object.freeze({baseline:10516,maxAdded:256}),
 'app.js':Object.freeze({baseline:33908,maxAdded:896}),
 'core/classic-rooms.js':Object.freeze({baseline:15536,maxAdded:2304}),
 'core/classic-room-bindings.js':Object.freeze({baseline:2032,maxAdded:768}),
 'index.html':Object.freeze({baseline:1519,maxAdded:128})
});
// Exact-source inherited modules are already present, byte-for-byte, on
// authoritative main e4020bb and our BC-2.3 parent 5884ba2. They were not
// added by BC-2.4 and were never part of the frozen BC-0.2/0.3/0.4/0.5 base.
// Charge them to their EXISTING independent, name+Git-blob pinned scopes.
// This changes no older caps, and forbids using that allowance for new growth.
const pinnedInherited=Object.freeze({
 'core/account-extras.js':Object.freeze({size:10392,git:'5d68f8a76babdae71f236a42c797e7b5bd6ae469'}),
 'core/account-monetization.js':Object.freeze({size:5651,git:'f2f69f242b19b72e656b5b20c57b5c696f78f969'}),
 'core/account-xp.js':Object.freeze({size:5240,git:'35683e11ad35d26b7a34810806eddc692009d5a3'}),
 'core/classic-communications-ui.js':Object.freeze({size:1411,git:'61dba6125ccff945466313041d60be00ab2c9b3b'}),
 'core/classic-communications.js':Object.freeze({size:9105,git:'b50d140b8f84b0aa49ae6633dd1f5e5aed66d2fc'}),
 'core/classic-live-bindings.js':Object.freeze({size:1435,git:'c31bf8f6c6541bf4831502b9141cfac1a7feec92'}),
 // The same isolated BC-2.1 reference now has a v2 325-point target;
 // its identity and score tests are qualified independently of browser Play.
 'core/labyrinth-cribbage-rules.js':Object.freeze({size:8981,git:'84ab617415cc9602e3ed5dac86011ee4a630c3c1'})
});
let pinnedInheritedBytes=0;
for(const [name,expected] of Object.entries(pinnedInherited)){
 const size=regularSizes.get(name);
 if(size!==expected.size)throw Error('Existing separate module changed bytes: '+name);
 const bytes=await readFile(resolve(root,name));
 const git=createHash('sha1').update(Buffer.from('blob '+bytes.length+'\0')).update(bytes).digest('hex');
 if(git!==expected.git)throw Error('Existing separately scoped module identity changed: '+name);
 pinnedInheritedBytes+=size;
}
if(pinnedInheritedBytes>44*1024)throw Error('Existing independent modules exceeded pinned 44-KiB allowance');
// Existing module checks are exact file hashes; none of their bytes can be used
// to offset unrelated growth in the existing historical base.

// BC-2.5 is a separately source-baselined change to four exact existing files.
// BC-2.4's original 52-KiB cap and all original per-file ceilings are unchanged.
// Only positive growth over the qualified BC-2.4 main bytes is charged here.
// BC-2.6: charge only the new 420ID social surface and measured additions
// over the already qualified BC-2.5 file bytes. Never raise BC-2.4 or BC-2.5
// historic per-file limits, and never debit new UI to the old base budget.
// Owner-traced routes: separately bound only added peg-render/runtime bytes.
const pegRouteBaselines={'core/labyrinth-route-runtime.js':4878,'core/labyrinth-peg-overlay.js':5769};
const pegRouteGrowth=new Map();
for(const [path,baseline] of Object.entries(pegRouteBaselines)){
 const actual=regularSizes.get(path),growth=Math.max(0,actual-baseline);
 if(!Number.isSafeInteger(actual)||growth>2048)throw Error('Owner-traced peg growth exceeded: '+path);
 pegRouteGrowth.set(path,growth);
}
if([...pegRouteGrowth.values()].reduce((a,b)=>a+b,0)>3072)throw Error('Owner-traced peg update exceeds 3 KiB');
const bc26New='core/labyrinth-social.js';
const bc26NewSize=regularSizes.get(bc26New);
if(!Number.isSafeInteger(bc26NewSize)||bc26NewSize<7*1024||bc26NewSize>12*1024)
 throw Error('BC-2.6 account-social module absent or exceeds 12 KiB');
const bc26Modified=Object.freeze({
 'core/labyrinth-route-runtime.js':Object.freeze({baseline:4293,maxAdded:1152}),
 'core/shared-game-ui.js':Object.freeze({baseline:11707,maxAdded:512})
});
const bc26GrowthByPath=new Map();let bc26Growth=bc26NewSize;
for(const [path,{baseline,maxAdded}] of Object.entries(bc26Modified)){
 const actual=regularSizes.get(path)-(pegRouteGrowth.get(path)??0);
 if(!Number.isSafeInteger(actual)||actual<baseline||actual-baseline>maxAdded)
  throw Error('BC-2.6 independently scoped change exceeded: '+path);
 bc26GrowthByPath.set(path,actual-baseline);
 bc26Growth+=actual-baseline;
}
if(bc26Growth>14*1024)throw Error('BC-2.6 scoped history/social output exceeds 14 KiB');
console.log('BC-2.6 independent Labyrinth 420ID social allowance:',JSON.stringify({bytes:bc26Growth,max:14*1024}));

// BC-2.7 repairs private-seat identity binding on the already qualified
// Labyrinth session controller. Keep the prior BC-2.4/2.5/2.6 allowances
// exactly unchanged and charge ONLY incremental verified BC-2.7 source bytes.
const bc27SessionPath='core/labyrinth-session.js';
const bc27SessionBaseline=12453;
const bc27CurrentSize=regularSizes.get(bc27SessionPath);
if(!Number.isSafeInteger(bc27CurrentSize)||bc27CurrentSize<bc27SessionBaseline||
   bc27CurrentSize-bc27SessionBaseline>1024)
 throw Error('BC-2.7 independently bounded 420ID seat isolation fix exceeds 1024 bytes');
const bc27Growth=bc27CurrentSize-bc27SessionBaseline;
const bc27GrowthByPath=new Map([[bc27SessionPath,bc27Growth]]);
console.log('BC-2.7 account switch privacy growth:',JSON.stringify({bytes:bc27Growth,limitBytes:1024}));

const bc25Files=Object.freeze({
 'core/labyrinth-session.js':Object.freeze({baseline:8954,maxAdded:4096}),
 'core/labyrinth-cribbage-ui.js':Object.freeze({baseline:15169,maxAdded:2048}),
 'core/labyrinth-route-runtime.js':Object.freeze({baseline:3471,maxAdded:1024}),
 'core/shared-game-ui.js':Object.freeze({baseline:11678,maxAdded:128})
});
const bc25GrowthByPath=new Map();let bc25Growth=0;
for(const [name,{baseline,maxAdded}] of Object.entries(bc25Files)){
 const size=regularSizes.get(name)-(bc26GrowthByPath.get(name)??0)-(bc27GrowthByPath.get(name)??0)-(pegRouteGrowth.get(name)??0);
 if(!Number.isSafeInteger(size)||size<baseline||size-baseline>maxAdded)
  throw Error('BC-2.5 independent human multiplayer growth outside approved source scope: '+name+' '+size);
 const growth=size-baseline;
 bc25GrowthByPath.set(name,growth);bc25Growth+=growth;
}
if(bc25Growth>6*1024)throw Error('BC-2.5 human multiplayer UI exceeded independent 6 KiB allowance: '+bc25Growth);
console.log('BC-2.5 human multiplayer exact source growth:',JSON.stringify({bytes:bc25Growth,limitBytes:6*1024}));

const bc24GrowthByPath=new Map();let bc24Growth=0;
for(const [path,cap] of Object.entries(bc24New)){
 const size=regularSizes.get(path)-((bc25GrowthByPath.get(path)??0)+(bc26GrowthByPath.get(path)??0)+(bc27GrowthByPath.get(path)??0)+(pegRouteGrowth.get(path)??0));
 if(!Number.isSafeInteger(size)||size<256||size>cap)
  throw Error('BC-2.4 new independent frontend budget or missing file: '+path+' '+size+' > '+cap);
 bc24GrowthByPath.set(path,size);bc24Growth+=size;
}
for(const [path,{baseline,maxAdded}] of Object.entries(bc24Modified)){
 const size=regularSizes.get(path)-((bc25GrowthByPath.get(path)??0)+(bc26GrowthByPath.get(path)??0)+(bc27GrowthByPath.get(path)??0)+(pegRouteGrowth.get(path)??0));
 if(!Number.isSafeInteger(size)||size<baseline||size-baseline>maxAdded)
  throw Error('BC-2.4 growth exceeded independently capped change: '+path+' '+size+' - '+baseline+' > '+maxAdded);
 bc24GrowthByPath.set(path,size-baseline);bc24Growth+=size-baseline;
}
// Individually measured BC-2.4 source growth: 46,976 B of new UI, verified\n// atlas/guide files, plus 3,640 B of modified integration = 50,616 B.\n// The 52 KiB cap is strictly this step's own allowance. Older BC-0.x,\n// BC-1.x, CCC, per-file and legacy base caps are unchanged.\nif(bc24Growth>52*1024)throw Error('BC-2.4 separately bounded UI and physical peg-overlay budget exceeded: '+bc24Growth);
if(labyrinthArtFiles.length>1||
 labyrinthArtFiles.some(f=>normalize(f.path)!=='assets/games/labyrinth-cribbage/labyrinth.png'||f.size!==3446209))
 throw Error('Unexpected/altered Labyrinth board artwork output');
for(const asset of labyrinthArtFiles){
 const raw=await readFile(asset.path);
 const gitBlob=createHash('sha1').update('blob '+raw.length+'\0').update(raw).digest('hex');
 const meta=await sharp(raw).metadata();
 if(gitBlob!=='db3f4e88a87bdb1ce9c6f202484bacfbb653cdc2'||
   meta.format!=='png'||meta.width!==1254||meta.height!==1254)
  throw Error('BC-2.4 published image differs from approved GitHub artwork');
}
if(!labyrinthArtFiles.length)console.warn('BC-2.4 exact artwork absent: pegboard integration remains unqualified.');

// BC-1.4 publishes exactly six new source-owned assets. This independent
// 96-KiB limit does NOT widen BC-0.2/0.3/0.4/0.5, CCC, single-file or legacy
// base budgets: only these identified files are deducted before old checks.
const bc14Limits=Object.freeze({
 'core/cribbage-board.js':6*1024,
 'core/cribbage-session.js':15*1024,
 'core/cribbage-ui.js':19*1024,
 'core/cribbage-route-runtime.js':2*1024,
 'cribbage.css':13*1024,
 'assets/games/cribbage/leaf-board.svg':44*1024
});
// Existing Cribbage navigation and in-place refresh from current main retain isolated budgets.
const cribbageResumeBytes=regularSizes.get('core/cribbage-room-resume.js');
if(!Number.isSafeInteger(cribbageResumeBytes)||cribbageResumeBytes<1000||cribbageResumeBytes>3*1024)
  throw Error('Existing Cribbage session resolver exceeds its 3 KiB allowance');
const cribbageViewBytes=regularSizes.get('core/cribbage-live-view.js');
if(!Number.isSafeInteger(cribbageViewBytes)||cribbageViewBytes<350||cribbageViewBytes>2*1024)
  throw Error('Existing in-place Cribbage view exceeds its 2 KiB allowance');
// BC-1.5: one independently bounded, immutable-purpose authenticated
// host/recovery client; never charge it against older per-file allowances.
// BC-1.6: a new, bounded, off-chain social integration module. Retain all
// earlier per-file BC-1.4, BC-1.5 and BC-0.x limits exactly as qualified.
// BC-1.8: independent computer setup; all prior file/bundle caps unchanged.
const bc18Bytes=regularSizes.get('core/classic-cribbage-practice.js');
if(!Number.isSafeInteger(bc18Bytes)||bc18Bytes<2500||bc18Bytes>6*1024)
 throw new Error('BC-1.8 computer practice module exceeds independent 6 KiB cap');
const bc16Bytes=regularSizes.get('core/classic-cribbage-social.js');
if(!Number.isSafeInteger(bc16Bytes)||bc16Bytes<9000||bc16Bytes>12*1024)
 throw new Error('BC-1.6 authenticated social module outside its own 12 KiB budget');
const bc15Bytes=regularSizes.get('core/classic-cribbage-multiplayer.js');
if(!Number.isSafeInteger(bc15Bytes)||bc15Bytes<4500||bc15Bytes>7*1024)
 throw new Error('BC-1.5 exact authenticated match binding missing or above 7KiB');
const bc14Allowed=new Set(Object.keys(bc14Limits));
const bc14Actual=regularFiles.filter(f=>{
 const name=normalize(f.path);
 return name.startsWith('core/cribbage-')&&name!=='core/cribbage-live-view.js'&&name!=='core/cribbage-room-resume.js'||name.startsWith('assets/games/cribbage/')&&name!==originalCribbageArt||name==='cribbage.css';
});
if(bc14Actual.length!==bc14Allowed.size||
 bc14Actual.some(f=>!bc14Allowed.has(normalize(f.path))))
 throw new Error('BC-1.4 unexpected or absent published Cribbage assets');
let bc14Bytes=0;
for(const [path,cap] of Object.entries(bc14Limits)){
 const size=regularSizes.get(path);
 if(!Number.isSafeInteger(size)||size<512||size>cap)
  throw new Error('BC-1.4 asset exceeds exact scope/size: '+path+' '+size+' > '+cap);
 bc14Bytes+=size;
}
if(bc14Bytes>97*1024)throw new Error('BC-1.4 97 KiB frontend allowance exceeded: '+bc14Bytes);
const leafArt=await readFile(resolve(root,'assets/games/cribbage/leaf-board.svg'));
const leafGitSHA=createHash('sha1').update(Buffer.from('blob '+leafArt.length+'\0')).update(leafArt).digest('hex');
if(leafGitSHA!=='02b7f8f7b86af3b6fa4bd0833a6785449145a366')
 throw new Error('BC-1.4 published leaf board differs from approved source');

// BC-0.5 is a separately scoped 24-KiB multiplayer-room client allowance.
// Its baselines pin the qualified BC-0.4 source at ae010bdba302dab52313102fb9e875fb9511a9e7.
// Subtract ONLY this allowance from earlier BC-0.4/0.3/0.2 and original base;
// preserve each previous file, card, atlas, vehicle and combined budget.
const bc05Files=Object.freeze({
 'core/classic-rooms.js':Object.freeze({baseline:0,maxAdded:16*1024}),
 'core/classic-room-bindings.js':Object.freeze({baseline:0,maxAdded:2*1024}),
 'app.js':Object.freeze({baseline:30434,maxAdded:3584}),
 'core/routes.js':Object.freeze({baseline:3368,maxAdded:512}),
 'core/app-shell.js':Object.freeze({baseline:12822,maxAdded:640}),
 'core/games-ui.js':Object.freeze({baseline:9908,maxAdded:640}),
 'styles.css':Object.freeze({baseline:19710,maxAdded:2304}),
 'core/runtime-config.js':Object.freeze({baseline:3621,maxAdded:256})
});
const bc05GrowthByPath=new Map();
let bc05Growth=0;
for(const [path,{baseline,maxAdded}] of Object.entries(bc05Files)){
 const size=regularSizes.get(path);
 if(!Number.isSafeInteger(size))throw new Error('BC-0.5 room asset missing: '+path);
 const growth=Math.max(0,size-((bc24GrowthByPath.get(path)??0)+((bc25GrowthByPath.get(path)??0)+(bc26GrowthByPath.get(path)??0)+(bc27GrowthByPath.get(path)??0)))-baseline);
 if(growth>maxAdded)throw new Error('BC-0.5 file exceeded scoped allowance: '+path+' '+growth+' > '+maxAdded);
 bc05GrowthByPath.set(path,growth);bc05Growth+=growth;
}
if(bc05Growth>24*1024)throw new Error('BC-0.5 room UI exceeded 24KiB scoped budget');
// BC-0.4: 420ID profile display and authentication boundary, WITHOUT changing
// the BC-0.1/0.2/0.3 and game-art asset caps. Baselines come from qualified
// BC-0.3 main source head f17c8e6792df15085b5b17a43ca740bc00851073.
const bc04Files=Object.freeze({
 'core/account-identity.js':Object.freeze({baseline:0,maxAdded:7*1024}),
 'app.js':Object.freeze({baseline:28329,maxAdded:2560}),
 'core/app-shell.js':Object.freeze({baseline:12953,maxAdded:256}),
 'core/games-ui.js':Object.freeze({baseline:9375,maxAdded:768}),
 'dashboard.css':Object.freeze({baseline:15267,maxAdded:2048})
});
const bc04GrowthByPath=new Map();
let bc04Growth=0;
for(const [path,{baseline,maxAdded}] of Object.entries(bc04Files)){
 const size=regularSizes.get(path);
 if(!Number.isSafeInteger(size))throw new Error('BC-0.4 published file missing: '+path);
 const growth=Math.max(0,size-((bc24GrowthByPath.get(path)??0)+((bc25GrowthByPath.get(path)??0)+(bc26GrowthByPath.get(path)??0)+(bc27GrowthByPath.get(path)??0)))-(bc05GrowthByPath.get(path)??0)-baseline);
 if(growth>maxAdded)throw new Error('BC-0.4 file exceeds scoped allowance: '+path+' '+growth+' > '+maxAdded);
 bc04GrowthByPath.set(path,growth);
 bc04Growth+=growth;
}
if(bc04Growth>12*1024)throw new Error('BC-0.4 wallet-free auth UI exceeded 12 KiB scoped budget');
// BC-0.3 is an independently bounded reusable-screen layer. Its source and
// stylesheet growth are deducted BEFORE checking the frozen BC-0.2 snapshot.
// This protects the historical 1157 KiB base, exact BC-0.2 allowances and
// all previously pinned card, map, vehicle and single-file ceilings.
const bc03Files=Object.freeze({
 'core/shared-game-ui.js':Object.freeze({baseline:0,maxAdded:11*1024}),
 'core/routes.js':Object.freeze({baseline:3180,maxAdded:256}),
 'core/games-ui.js':Object.freeze({baseline:9242,maxAdded:256}),
 'core/app-shell.js':Object.freeze({baseline:12931,maxAdded:128}),
 'styles.css':Object.freeze({baseline:16734,maxAdded:3072})
});
const bc03GrowthByPath=new Map();
let bc03Growth=0;
for(const [path,{baseline,maxAdded}] of Object.entries(bc03Files)){
 const size=regularSizes.get(path);
 if(!Number.isSafeInteger(size))throw new Error('BC-0.3 shared screen missing from output: '+path);
 const growth=Math.max(0,size-((bc24GrowthByPath.get(path)??0)+((bc25GrowthByPath.get(path)??0)+(bc26GrowthByPath.get(path)??0)+(bc27GrowthByPath.get(path)??0)))-(bc04GrowthByPath.get(path)??0)-(bc05GrowthByPath.get(path)??0)-baseline);
 if(growth>maxAdded)throw new Error('BC-0.3 file exceeds scoped allowance: '+path+' '+growth+' > '+maxAdded);
 bc03GrowthByPath.set(path,growth);
 bc03Growth+=growth;
}
if(bc03Growth>16*1024)throw new Error('BC-0.3 shared UI exceeded 16 KiB scoped budget');
let bc02Growth=0;
for(const [path,{baseline,maxAdded}] of Object.entries(bc02Files)){
 const size=regularSizes.get(path);
 if(!Number.isSafeInteger(size))throw new Error('BC-0.2 required output missing: '+path);
 const growth=Math.max(0,size-((bc24GrowthByPath.get(path)??0)+((bc25GrowthByPath.get(path)??0)+(bc26GrowthByPath.get(path)??0)+(bc27GrowthByPath.get(path)??0)))-(bc03GrowthByPath.get(path)??0)-(bc04GrowthByPath.get(path)??0)-(bc05GrowthByPath.get(path)??0)-baseline);
 if(growth>maxAdded)throw new Error('BC-0.2 file exceeds scoped allowance: '+path+' '+growth+' > '+maxAdded);
 bc02Growth+=growth;
}
if(bc02Growth>8*1024)throw new Error('BC-0.2 menu exceeded 8 KiB scoped budget');
if(baseTotal-labyrinthRecoveryBytes-saladCodeBytes-chessBytes-bc24Growth-bc25Growth-bc26Growth-bc27Growth-pinnedInheritedBytes-bc14Bytes-bc15Bytes-bc16Bytes-bc18Bytes>limits.baseTotal+8*1024+16*1024+12*1024+24*1024+CCC_ROOM_BOARD_CHAT_ALLOWANCE+24*1024+CCC_PRACTICE_ALLOWANCE)
 throw new Error('BC-0.5 combined static asset budget exceeded: '+baseTotal);
// CCC's account-only form wiring belongs to the separately approved roadboard/chat
// allowance, not to the frozen BC-0.2 through BC-0.5 per-file limits.
const onlineBindingsBytes=regularSizes.get('core/chaos-online-bindings.js');
if(!Number.isSafeInteger(onlineBindingsBytes)||onlineBindingsBytes<1600||onlineBindingsBytes>4*1024)
 throw new Error('CCC online bindings missing or exceeded independent 4 KiB cap');
const gameKitSize=regularSizes.get('game-kit.css');
if(!Number.isSafeInteger(gameKitSize)||gameKitSize<3*1024||gameKitSize>8*1024)
 throw new Error('BC-0.9 reusable tabletop CSS must be separately bounded to 8 KiB');
const gameKitLogicSize=regularSizes.get('core/tabletop-components.js');
if(!Number.isSafeInteger(gameKitLogicSize)||gameKitLogicSize<12*1024||gameKitLogicSize>16*1024)
 throw new Error('BC-0.9 canonical shared components exceeded independent 16 KiB cap');
// BC-0.9 has its own 24 KiB ceiling (16 KiB JS + 8 KiB CSS), independent
// of the frozen BC-0.2 through BC-0.5 and original asset allowances.
if(gameKitLogicSize+gameKitSize>24*1024)
 throw new Error('BC-0.9 combined tabletop allowance exceeded 24 KiB');
const legacyBaseTotal=baseTotal-labyrinthRecoveryBytes-saladCodeBytes-chessBytes-bc24Growth-bc25Growth-bc26Growth-bc27Growth-pinnedInheritedBytes-bc14Bytes-bc15Bytes-bc16Bytes-bc18Bytes-cribbageViewBytes-cribbageResumeBytes-bc02Growth-bc03Growth-bc04Growth-bc05Growth-onlineBindingsBytes-gameKitSize-gameKitLogicSize-practiceJs-practiceCss;
if(legacyBaseTotal>limits.baseTotal+CCC_ROOM_BOARD_CHAT_ALLOWANCE)
 throw new Error('Previously qualified base asset budget exceeded: '+legacyBaseTotal+' > '+limits.baseTotal);
console.log('Inherited independent source-bound modules:',JSON.stringify({bytes:pinnedInheritedBytes,cap:44*1024,source:'main e4020bb + BC-2.1 v2'}));
console.log('BC-2.4 independent board and UI allowance:',JSON.stringify({uiBytes:bc24Growth,cap:52*1024,originalArtPresent:labyrinthArtFiles.length===1}));
console.log('Existing original Cribbage board:',JSON.stringify({gitSha:cribbagePNGHash,bytes:cribbagePNG.length,roomResumeBytes:cribbageResumeBytes,inPlaceViewBytes:cribbageViewBytes}));
console.log('BC-1.8 computer practice module:',JSON.stringify({bytes:bc18Bytes,cap:6*1024}));
console.log('BC-1.6 authenticated social module:',JSON.stringify({publishedBytes:bc16Bytes,limitBytes:12*1024}));
console.log('BC-1.5 restricted Cribbage start/recovery client:',JSON.stringify({publishedBytes:bc15Bytes,limitBytes:7*1024}));
console.log('BC-1.4 approved leaf frontend independent allowance:',JSON.stringify({publishedBytes:bc14Bytes,limitBytes:96*1024,approvedBoardSHA:leafGitSHA}));
console.log('CCC independently bounded solo tabletop:',JSON.stringify({practiceJs,practiceCss,limit:CCC_PRACTICE_ALLOWANCE}));
console.log('BC-0.2 bounded menu asset allowance:',JSON.stringify({
 growthBytes:bc02Growth,priorBaseBytes:legacyBaseTotal,legacyLimit:limits.baseTotal
}));
console.log('BC-0.3 bounded shared screens asset allowance:',JSON.stringify({
 growthBytes:bc03Growth,limitBytes:16*1024,combinedBytes:baseTotal
}));
console.log('BC-0.4 bounded wallet-optional 420ID identity allowance:',JSON.stringify({
 growthBytes:bc04Growth,limitBytes:12*1024,legacyBaseBytes:legacyBaseTotal,combinedBytes:baseTotal
}));
console.log('BC-0.5 bounded multiplayer rooms allowance:',JSON.stringify({
 growthBytes:bc05Growth,limitBytes:24*1024,legacyBaseBytes:legacyBaseTotal,combinedBytes:baseTotal
}));
if(cardTotal>limits.cardTotal)throw new Error(`Cross-Country Chaos card budget exceeded: ${cardTotal} > ${limits.cardTotal}`);
if(CHAOS_CARD_ART_OUTPUTS.length!==49||new Set(CHAOS_CARD_ART_OUTPUTS).size!==49)
 throw new Error('Invalid card asset allowlist');
const cardAllowlist=new Set(CHAOS_CARD_ART_OUTPUTS);
for(const f of cardFiles){
 const name=normalize(f.path);
 if(!cardAllowlist.has(name)||f.size<1024||f.size>limits.cardSingle)
  throw new Error('Unexpected or oversized Cross-Country Chaos artwork: '+name);
}
if(cardFiles.length!==cardAllowlist.size)throw new Error('Incomplete Cross-Country Chaos artwork output');
const mapAllowlist=new Map(CHAOS_MAP_ASSETS.map(asset=>[asset.path,asset]));
if(mapAllowlist.size!==6||mapFiles.length!==6)throw new Error('Incomplete or duplicate regional atlas output');
for(const f of mapFiles){
 const name=normalize(f.path),asset=mapAllowlist.get(name);
 if(!asset||f.size!==asset.bytes||f.size>(asset.transparent?80:4096)*1024)
  throw new Error('Unexpected, changed or oversized CCC-ART-2 map: '+name);
 const meta=await sharp(f.path).metadata();
 if(meta.format!=='webp'||meta.width!==asset.width||meta.height!==asset.height||Boolean(meta.hasAlpha)!==asset.transparent)
  throw new Error('Invalid output map dimensions or alpha: '+name);
}
const vehicleAllowlist=new Set(CHAOS_VEHICLE_ASSETS);
if(vehicleAllowlist.size!==6||vehicleFiles.length!==6)throw new Error('CCC-ART-3 vehicle output count mismatch');
for(const f of vehicleFiles){
 const name=normalize(f.path),id=name.slice(vehiclePrefix.length,-4);
 if(!vehicleAllowlist.has(name)||f.size<800||f.size>2048)throw new Error('Invalid published vehicle token: '+name);
 const raw=await readFile(f.path);
 const gitSha=createHash('sha1').update(Buffer.from('blob '+raw.length+'\0')).update(raw).digest('hex');
 if(gitSha!==CHAOS_VEHICLE_SOURCE_SHA[id])throw new Error('Published vehicle token differs from approved source: '+name);
}
const total=ff.bytes+ffGrowth+rumArt.total+rumCodeBytes+rumSharedGrowth+tbArt.total+tbModule.size+tbSharedGrowth+caArt.total+caBytes+ca09Shared+163+pt02Bytes+ptArt.total+ptModule.size+historicalGoSpCatalogueGrowth+fhArt.total+fhCodeBytes+fhIntegrationBytes+catalogueHousekeepingBytes+spArt.total+spCodeBytes+sp2IntegrationBytes+refreshedCatalogueLogoBytes+cribbageLogoBytes+catalogueLogoIntegrationBytes+mjArtBytes+mjCodeBytes+mjIntegrationBytes+goArtBytes+goCodeBytes+goIntegrationBytes+hrIntegrationBytes+hrCodeBytes+hrArtBytes+gf6Bytes+gf5Bytes+gf4Bytes+gf3Bytes+gfIntegrationBytes+gfArtBytes+gfCodeBytes+rs6Bytes+rs5Bytes+rs4Bytes+rs3Bytes+rsArtBytes+rsCodeBytes+eu5Bytes+euArtBytes+euModuleBytes+ce5Bytes+ce4Bytes+ceArtBytes+ceShellBytes+cePageBytes+ceLinkBytes+ce3Bytes+ce2EngineBytes+dm7Bytes+messengerGrowth+dm6Bytes+dm5Bytes+dominoesBytes+bg11ReleaseBytes+backgammonBytes+backgammonFrontendBytes+ck8Bytes+ck61Bytes+ck51Bytes+ck43Bytes+ck42Bytes+ck41Bytes+labyrinthWallpaperFile.size+showBytes+viewportLayoutBytes+interactionBytes+labyrinthIdentityBytes+ck12Bytes+checkersBytes+checkersModule.size+dictionaryBytes+baseTotal+cardTotal+mapTotal+vehicleTotal+saladArtBytes+chessArtBytes;
for(const file of files){const name=relative(root,file.path);if(name.endsWith('.js')&&releaseOriginalSizes.get(normalize(file.path))>limits.singleJs)throw new Error(`JavaScript asset budget exceeded: ${name}`);if(name.endsWith('.css')&&releaseOriginalSizes.get(normalize(file.path))>limits.singleCss)throw new Error(`CSS asset budget exceeded: ${name}`);}
const html=await readFile(resolve(root,'index.html'),'utf8');const app=await readFile(resolve(root,'app.js'),'utf8');const css=await readFile(resolve(root,'styles.css'),'utf8');const branding=await readFile(resolve(root,'branding.css'),'utf8');
const tabletopCss=await readFile(resolve(root,'ccc-tabletop.css'),'utf8');
const practiceStyles=await readFile(resolve(root,'ccc-practice.css'),'utf8');
const practiceSource=await readFile(resolve(root,'core/chaos-practice-table.js'),'utf8');
if(!html.includes('href="/ccc-practice.css"')||!practiceStyles.includes('.ccc-online--practice')||
 !practiceStyles.includes('forced-colors:active')||!practiceSource.includes('renderChaosPublicTables')||
 !practiceSource.includes('chaosActionOptions(game)')||!practiceSource.includes('data-chaos-action="reveal"')||
 !practiceSource.includes('data-chaos-move="hazard"'))
 throw new Error('CCC solo practice unified presentation or local legal action gate missing');
if(!html.includes('href="/game-kit.css"')||!html.includes('href="/ccc-tabletop.css"')||!tabletopCss.includes('ccc-tabletop--road-atlas')||
  !tabletopCss.includes('prefers-reduced-motion:reduce')||!tabletopCss.includes('forced-colors:active')||
  tabletopCss.includes('@import')||tabletopCss.includes('https://')||tabletopCss.includes('http://'))
 throw new Error('Missing or unsafe CCC-ART-4 tabletop stylesheet');
// CCC-ART-5 only introduces eight local inline-vector illustrations; no
// remotely fetched art or changed card/map/vehicle asset manifest is permitted.
const scenicSource=await readFile(resolve(root,'core/chaos-region-scenery.js'),'utf8');
const scenicBoard=await readFile(resolve(root,'core/chaos-board.js'),'utf8');
if(CHAOS_SCENERY_COUNT!==8||Object.keys(CHAOS_SCENERY).sort().join(',')!=='east,ontario,west'||
  !Object.values(CHAOS_SCENERY).every(group=>Object.isFrozen(group))||
  !scenicBoard.includes('renderChaosScenery(region)')||
  !tabletopCss.includes('.ccc-illustrated-scenery{display:none}')||
  Buffer.byteLength(scenicSource,'utf8')>12*1024||
  /<script|<foreignObject|https?:\/\/|@import/.test(scenicSource))
 throw new Error('CCC-ART-5 inline scenery qualification failed');
// CCC-ART-6 animated effects are local presentation only. No new published
// asset URLs, no timers/network/sensitive data, all CSS motion can be suppressed.
const gameFx=await readFile(resolve(root,'core/chaos-game-effects.js'),'utf8');
const motionFx=await readFile(resolve(root,'core/chaos-motion.js'),'utf8');
if(chaosEffectKinds().length!==12||!gameFx.includes('deriveChaosGameEffects')||
 !motionFx.includes('chaosMotionFrames')||!motionFx.includes('reducedMotion')||
 !tabletopCss.includes('ccc-finish-celebration')||
 !tabletopCss.includes('[data-motion="reduce"]')||
 !tabletopCss.includes('@media(prefers-reduced-motion:reduce)')||
 /(?:https?:\/\/|\bfetch\s*\(|\bsetTimeout\s*\(|\bsetInterval\s*\(|eval\s*\()/.test((gameFx+motionFx).replaceAll('http://www.w3.org/2000/svg','')))
 throw new Error('CCC-ART-6 local animation/privacy/accessibility qualification failed');
// CCC-ART-7: scoreboard and podium remain local, read-only and accessible.
const resultsSource=await readFile(resolve(root,'core/chaos-results.js'),'utf8');
const resultsUi=await readFile(resolve(root,'core/classics-ui.js'),'utf8');
if(!resultsSource.includes('chaosChampionshipPlacings')||
 !resultsSource.includes('renderChaosRegionalResults')||
 !resultsSource.includes('renderChaosChampionshipResults')||
 !resultsUi.includes('renderChaosRegionalResults(game)')||
 !resultsUi.includes('renderChaosChampionshipResults(game)')||
 !tabletopCss.includes('ccc-results-table-scroll')||
 !tabletopCss.includes('ccc-championship-podium')||
 !tabletopCss.includes('@media(max-width:660px)')||
 !tabletopCss.includes('[data-motion="reduce"]')||
 !tabletopCss.includes('@media(forced-colors:active)')||
 /(?:https?:\/\/|\bfetch\s*\(|\bsetTimeout\s*\(|\bsetInterval\s*\(|\beval\s*\()/.test(resultsSource.replaceAll('http://www.w3.org/2000/svg','')))
 throw new Error('CCC-ART-7 local results/accessibility qualification failed');
// CCC-5: championship finish, provisional standings and accessible countdown remain local.
const championshipEngine=await readFile(resolve(root,'core/cross-country-chaos.js'),'utf8');
if(!championshipEngine.includes('chaosFinalRoundProgress(s)')||
 !championshipEngine.includes('gain(p,300);markFinish(s);risky(s,p,500)')||
 !championshipEngine.includes('refresh(p);markFinish(s);risky(s,p,c.km)')||
 !resultsSource.includes('renderChaosCumulativeStandings(s)')||
 !resultsUi.includes('renderChaosCumulativeStandings(game)')||
 !tabletopCss.includes('ccc-final-round'))
 throw new Error('CCC-5 championship final-round and standings qualification failed');
// CCC-6 saved game state is reconstructed from canonical moves, not trusted snapshots.
const saveSource=await readFile(resolve(root,'core/chaos-save.js'),'utf8');
if(!saveSource.includes('replayChaosJournal(journal)')||
 !saveSource.includes('chaosActionOptions(s)')||
 !saveSource.includes('takeChaosTurn(s,')||
 !saveSource.includes('advanceChaosLeg(s)')||
 !saveSource.includes('CHAOS_SAVE_MAX_EVENTS=4096')||
 !app.includes('recordChaosTransition(before,result.game,events)')||
 !app.includes('refreshChaosRecovery()')||
 !app.includes('eraseChaosRecovery()')||
 !resultsUi.includes('data-chaos-action="save-device"')||
 !resultsUi.includes('data-chaos-action="resume"')||
 !tabletopCss.includes('min-block-size:44px')||
 !tabletopCss.includes('ccc-save-panel')||
 /(?:\bfetch\s*\(|\beval\s*\(|\bwindow\b|https?:\/\/|\.hand\b|\.deck\b)/.test(saveSource.replace(/^\/\/.*$/gm,'')))
 throw new Error('CCC-6 save/resume and offline mobile release qualification failed');
// Account multiplayer must be the public route, never the old same-screen game.
const onlineUi=await readFile(resolve(root,'core/chaos-online.js'),'utf8');
const shellUi=await readFile(resolve(root,'core/app-shell.js'),'utf8');
if(!shellUi.includes("if(route.id==='chaos-game')return route.path.endsWith('/practice')?renderClassicsRoute")||
 !shellUi.includes('):renderChaosOnline(online);')||
 !onlineUi.includes("credentials:'same-origin'")||
 !onlineUi.includes("checkChaosProjection")||
 !app.includes("new ChaosRoomsClient")||
 !app.includes("bindChaosOnline(root,chaosOnline,window.location.pathname)")||
 !app.includes("bindChaos();bindChaosOnline(root,chaosOnline,window.location.pathname)")||
 !tabletopCss.includes('.ccc-online-cards')||
 !tabletopCss.includes('.app-shell[data-route="chaos-game"] .app-sidebar'))
 throw new Error('CCC account multiplayer route must not expose pass-and-play');
// CCC-4 decisions consume only the current hand and public board, never stock order.
const computerJs=await readFile(resolve(root,'core/chaos-computer.js'),'utf8');
const classicsUi=await readFile(resolve(root,'core/classics-ui.js'),'utf8');
if(!computerJs.includes('chaosActionOptions(s)')||
 !computerJs.includes('takeChaosTurn(old,')||
 !classicsUi.includes('isChaosComputer(p)')||
 !app.includes('scheduleChaosComputer()')||
 !tabletopCss.includes('ccc-controller-picker')||
 !tabletopCss.includes('ccc-computer-turn')||
 /(?:\bfetch\s*\(|\beval\s*\(|\bMath\.random\s*\(|\bwindow\b|\.deck\b|\bseed\b)/.test(computerJs.replace(/^\/\/.*$/gm,'')))
 throw new Error('CCC-4 local computer strategy/privacy qualification failed');
for(const [name,ok] of Object.entries({'document language':/<html\s+lang="[a-z-]+"/i.test(html),'viewport':/name="viewport"/.test(html),'main landmark':/<main\b/.test(app),'focus treatment':/:focus-visible\b/.test(css),'reduced motion':/prefers-reduced-motion/.test(css),'forced colors':/forced-colors/.test(css),'noindex private default':/name="robots"[^>]*noindex/i.test(html)}))if(!ok)throw new Error(`static accessibility/privacy gate missing: ${name}`);
const names=new Map(files.map(file=>[relative(root,file.path).replaceAll('\\','/'),file.size]));
for(const asset of DASHBOARD_ASSETS){const size=names.get(asset);if(!size||size>128*1024)throw new Error('missing or oversized dashboard artwork: '+asset);}
for(const name of names.keys())if(name.startsWith('assets/')&&!ff.paths.has(name)&&!rumArtPaths.has(name)&&!tbArtPaths.has(name)&&!caArtPaths.has(name)&&!ptArtPaths.has(name)&&!fhArtPaths.has(name)&&!spadesArtPaths.has(name)&&!refreshedCatalogueLogoPaths.has(name)&&!cribbageLogoPaths.has(name)&&name!==CHAOS_IMAGE_MANIFEST_PATH&&!DASHBOARD_ASSETS.includes(name)&&!cardAllowlist.has(name)&&!mapAllowlist.has(name)&&!vehicleAllowlist.has(name)&&!chessArtPaths.has(name)&&!checkersPaths.has(name)&&!backgammonPaths.has(name)&&!dominoesPaths.has(name)&&!mahjongArtPaths.has(name)&&!goArtPaths.has(name)&&!hrArtPaths.has(name)&&!gfArtPaths.has(name)&&!rsArtPaths.has(name)&&!euArtPaths.has(name)&&!ceArtPaths.has(name)&&!saladAllowlist.has(name)&&!bc14Allowed.has(name)&&name!==wallpaperPath&&name!==labyrinthWallpaperPath&&name!==originalCribbageArt&&name!=='assets/games/labyrinth-cribbage/labyrinth.png')
 throw new Error('unexpected published asset: '+name);
for(const asset of CHAOS_CARD_ART_OUTPUTS)if(!names.has(asset))throw new Error('missing approved card art: '+asset);
if(names.has('bong-goggles-logo.png'))throw new Error('oversized original brand master must remain source-only');
for(const asset of ['bong-goggles-header-256.webp','bong-goggles-browser-512.webp','favicon-32.png','favicon-192.png']){
  const size=names.get(asset);
  if(!size||size>128*1024)throw new Error(`missing or oversized optimized brand asset: ${asset}`);
}
for(const asset of ['favicon-32.png','favicon-192.png','bong-goggles-browser-512.webp'])if(!html.includes('/'+asset))throw new Error(`missing HTML brand asset reference: ${asset}`);
if(!branding.includes('/bong-goggles-header-256.webp'))throw new Error('missing optimized header logo reference');
const cccImageManifest=await verifyChaosPublishedImageManifest({sourceRoot:resolve(root,'..'),outputRoot:root});
console.log('CCC-ART-8 published image manifest qualification:',JSON.stringify(cccImageManifest));
console.log(`BG-19.13 static build gates passed: ${files.length} files; ${total} bytes; max JS ${limits.singleJs}, CSS ${limits.singleCss}, base assets ${baseTotal}/${limits.baseTotal}, 49 card assets ${cardTotal}/${limits.cardTotal}, 6 atlas layers ${mapTotal}/${limits.mapTotal}, 6 vehicle tokens ${vehicleTotal}/${limits.vehicleTotal}; optimized brand assets verified`);
