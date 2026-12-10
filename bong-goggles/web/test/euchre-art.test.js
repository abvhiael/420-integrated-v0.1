import test from 'node:test';
import assert from 'node:assert/strict';
import {resolve} from 'node:path';
import {EU_ART,EU_ART_BYTES,EU_PUBLISHED,EU_SOURCE_ONLY,EU_AVATARS,EU_RANKS,EU_SUITS,euArtUrl,euAvatarUrl,euCardFace} from '../core/euchre-art.js';
import {CE_AVATARS,ceArtUrl} from '../core/crazy-eights-art.js';
import {verifyEuchreArt,euArtBudget,cleanEuchreSprite,publishEuchreArt,verifyPublishedEuchreArt} from '../scripts/euchre-art-publish.mjs';
test('EU-2 source PNG inventory and exact blob integrity',async()=>{assert.equal(await verifyEuchreArt(resolve(import.meta.dirname,'..')),EU_ART_BYTES);assert.ok(EU_ART_BYTES<=euArtBudget);assert.ok(euArtUrl('euchre-wallpaper.png').endsWith('/euchre-wallpaper.png'));assert.throws(()=>euArtUrl('../a'));assert.ok(Object.isFrozen(EU_ART));});
test('EU-2 shares canonical Crazy Eights avatars without duplication',()=>{assert.equal(EU_AVATARS,CE_AVATARS);for(const name of EU_AVATARS)assert.equal(euAvatarUrl(name),ceArtUrl(name));assert.throws(()=>euAvatarUrl('avatars/frame-gold.png'));});
test('EU-2 all 24 physical cards have dynamic rank and canonical face/pip',()=>{const deck=EU_RANKS.flatMap(rank=>EU_SUITS.map(suit=>euCardFace(rank,suit)));assert.equal(new Set(deck.map(c=>c.rank+c.suit)).size,24);for(const c of deck){assert.equal(c.background,ceArtUrl('cards/card-face-template.png'));assert.equal(c.pip,ceArtUrl('suits/suit-'+c.suit+'.png'));}assert.throws(()=>euCardFace('8','clubs'));assert.throws(()=>euCardFace('A','../clubs'));});

import sharp from 'sharp';
import {mkdtemp,rm} from 'node:fs/promises';
import {tmpdir} from 'node:os';
test('EU-2 removes isolated faint residue and adds eight transparent pixels',async()=>{
 const raw=Buffer.alloc(20*20*4);
 for(let y=6;y<14;y++)for(let x=6;x<14;x++)raw[(y*20+x)*4+3]=255;
 raw[(2*20+2)*4+3]=30;
 const input=await sharp(raw,{raw:{width:20,height:20,channels:4}}).png().toBuffer();
 const {data,info}=await sharp(await cleanEuchreSprite(input)).raw().toBuffer({resolveWithObject:true});
 assert.equal(info.width,24);assert.equal(info.height,24);
 assert.equal(data[3],0);assert.equal(data[(8*24+8)*4+3],255);
});
test('EU-2 publishes only approved runtime sprites and exact wallpaper',async()=>{
 const root=resolve(import.meta.dirname,'..'),out=await mkdtemp(resolve(tmpdir(),'eu2-'));
 try{
  await publishEuchreArt(root,out);
  assert.ok(await verifyPublishedEuchreArt(root,out)>0);
  for(const n of EU_SOURCE_ONLY)assert.throws(()=>euArtUrl(n));
  for(const n of EU_PUBLISHED)assert.ok(euArtUrl(n).startsWith('/assets/games/euchre/'));
 }finally{await rm(out,{recursive:true,force:true});}
});
