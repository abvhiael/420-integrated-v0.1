import {fundedEntry} from '../src/funded-routes.js';
import test from 'node:test';import assert from 'node:assert/strict';import {readFileSync} from 'node:fs';import vm from 'node:vm';import {parseHTML} from 'linkedom';import {categories,resolveCatalogue,filterGames} from '../src/catalogue.js';import {createNativePreview} from '../src/previews.js';import {WalletIdentity,loadHistory} from '../src/wallet.js';import {createPractice} from '../src/practice-ui.js';
import {createSlotsLobby,slotMachineFromHash,slotMachinePath} from '../src/slots-lobby.js';
import {createMaryJanePractice} from '../src/mary-jane-ui.js';
import {createCannabisRoulette} from '../src/roulette-ui.js';
import {createBlackjackTable} from '../src/blackjack-ui.js';
import {createCannabisCowboyShell} from '../src/cannabis-cowboy-ui.js';
// These tests qualify lobby navigation rather than individual game engines.
const routeStub=(doc)=>{const root=doc.createElement('section');root.className='practice';return root;};
const themedStub=(doc,onBack)=>{const root=routeStub(doc);const back=doc.createElement('button');back.className='return';back.addEventListener('click',onBack);root.append(back);return root;};
const source=readFileSync(new URL('../src/main.js',import.meta.url),'utf8').replace(/^import .*;\n/gm,'');
function setup(provider=null,config=null,historyLoader=loadHistory){const {window,document}=parseHTML('<html><body><div id="app"></div></body></html>');let url='/';if(provider)window.ethereum=provider;if(config)window.BET_LOBBY_CONFIG=config;const context={window,document,URLSearchParams,createSlotsLobby,slotMachineFromHash,slotMachinePath,createMaryJanePractice,createCannabisRoulette,createBlackjackTable,createCannabisCowboyShell,createPestControlTable:()=>routeStub(document),createBuzzkillPractice:()=>routeStub(document),createDadsSecretStash:()=>routeStub(document),createRoyalKushTable:()=>routeStub(document),createPokerRoomLive:()=>routeStub(document),createPokerTournamentsPreview:()=>routeStub(document),createFantasySportsView:(doc,{onBack})=>themedStub(doc,onBack),createSportsbookView:(doc,{onBack})=>themedStub(doc,onBack),validFantasyTab:()=>null,validSportsbookTab:()=>null,categories,resolveCatalogue,filterGames,fundedEntry,WalletIdentity,createPractice:(id)=>createPractice(id,document),loadHistory:historyLoader,createNativePreview:(id)=>createNativePreview(id,document),history:{replaceState(_a,_b,p){url=p}},location:{pathname:'/',hash:''},console};vm.runInNewContext(source,context);return {window,document,get url(){return url}};}
function press(e,window){assert(e,'button not found');e.dispatchEvent(new window.Event('click',{bubbles:true}));}
test('13 tiles can launch view-only screens and return to lobby',()=>{const d=setup();assert.equal(d.document.querySelectorAll('.card').length,13);const cards=[...d.document.querySelectorAll('.card')];for(const card of cards){const name=card.querySelector('h2').textContent;press(card.querySelector('button'),d.window);if(name==="Racket's Loaded Dice"){assert(d.document.querySelector('.racket-scene-title .racket-title-png'));assert.equal(d.document.querySelector('.gamebar strong'),null);}else if(!['Fantasy Sports','Sportsbook'].includes(name)) assert.equal(d.document.querySelector('.immersive strong').textContent,name);assert(d.document.querySelector('.preview-screen')||d.document.querySelector('.read-only-view')||d.document.querySelector('.practice')||d.document.querySelector('.cr-game')||d.document.querySelector('.bj-casino')||d.document.querySelector('.slots-lobby'));press(d.document.querySelector('.immersive .return'),d.window);assert.equal(d.document.querySelectorAll('.card').length,13);assert.equal(d.url,'/');}});
test('filter controls and search update rendered cards',()=>{const d=setup();const poker=[...d.document.querySelectorAll('.categories button')].find(x=>x.textContent==='Poker');press(poker,d.window);assert.equal(d.document.querySelectorAll('.card').length,3);const search=d.document.querySelector('.search');search.value='video';search.dispatchEvent(new d.window.Event('input'));assert.equal(d.document.querySelectorAll('.card').length,1);assert.equal(d.document.querySelector('.card h2').textContent,'Royal Kush Video Poker');});
test('preview controls never offer active wallet or wager actions',()=>{const d=setup();for(const card of [...d.document.querySelectorAll('.card')]){press(card.querySelector('button'),d.window);assert.equal(d.document.querySelectorAll('.read-only-view button:not([disabled])').length,0);assert.equal(d.document.querySelectorAll('iframe').length,0);press(d.document.querySelector('.immersive .return'),d.window);}});

test('wallet is opt-in; history asks for one selected game and connected identity',async()=>{const calls=[],historyCalls=[],listeners={};const A='0x'+'a'.repeat(40);const p={on(e,f){listeners[e]=f},removeListener(e){delete listeners[e]},async request({method}){calls.push(method);if(method==='eth_accounts')return [];if(method==='eth_requestAccounts')return [A];if(method==='eth_chainId')return '0x1';throw Error('unexpected RPC')}};const d=setup(p,{historyEndpoint:'/api/history'},async(...args)=>{historyCalls.push(args);return []});await new Promise(resolve=>setImmediate(resolve));assert(!calls.includes('eth_requestAccounts'));press(d.document.querySelector('.wallet-action'),d.window);await new Promise(resolve=>setImmediate(resolve));assert(calls.includes('eth_requestAccounts'));assert(historyCalls.some(([path,account,chain,game])=>path==='/api/history'&&account===A&&chain===1&&game==='dice'));assert.equal(d.document.querySelectorAll('.card').length,13);});

test('canonical 420Bet logo is used on lobby header, footer, game header and footer',()=>{const d=setup();const path='/assets/420bet/brand/420bet-logo.png';const lobbyImages=[...d.document.querySelectorAll('header.top img, footer.site-footer img')];assert.equal(lobbyImages.length,2);assert(lobbyImages.every(img=>img.getAttribute('src')===path&&img.getAttribute('alt')==='420Bet'));press(d.document.querySelector('.card button'),d.window);const gameImages=[...d.document.querySelectorAll('header.gamebar img, footer.game-footer img')];assert.equal(gameImages.length,2);assert(gameImages.every(img=>img.getAttribute('src')===path));press(d.document.querySelector('.immersive .return'),d.window);assert.equal(d.document.querySelectorAll('footer.site-footer img').length,1);});
test('canonical PNG is configured as browser favicon and Apple touch icon',()=>{const markup=readFileSync(new URL('../index.html',import.meta.url),'utf8');const path='/assets/420bet/brand/420bet-logo.png';assert(markup.includes('rel="icon" type="image/png" href="'+path+'"'));assert(markup.includes('rel="apple-touch-icon" href="'+path+'"'));});

test('funded Dice has a separate pinned entry and practice navigation remains intact', () => {
  const deploymentSha256 = 'a'.repeat(64);
  const fundedRelease = {
    schema: '420bet-lobby-funded-v1', status: 'PROMOTED', products: {
      dice: { path: '/games/dice/', chainId: 31337, deploymentSha256 },
      roulette: { path: '/games/roulette/', chainId: 31337, deploymentSha256 },
    },
  };
  const { document } = setup(null, { fundedRelease });
  const links = [...document.querySelectorAll('.funded-entry')];
  assert.equal(links.length, 1);
  assert.equal(links[0].getAttribute('href'), '/games/dice/?mode=funded&chain=31337&release=' + deploymentSha256);
  assert.ok(links[0].parentNode.querySelector('button.open'));
  for (const change of [
    { status: 'UNPROMOTED' },
    { products: { dice: { ...fundedRelease.products.dice, path: '//example.org/games/dice/' } } },
    { products: { dice: { ...fundedRelease.products.dice, deploymentSha256: 'placeholder' } } },
  ]) {
    assert.equal(setup(null, { fundedRelease: { ...fundedRelease, ...change } }).document.querySelector('.funded-entry'), null);
  }
});
