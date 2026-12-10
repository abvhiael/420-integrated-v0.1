import test from 'node:test';
import assert from 'node:assert/strict';
import {resolve} from 'node:path';
import {EU_ART,EU_ART_BYTES,EU_AVATARS,EU_RANKS,EU_SUITS,euArtUrl,euAvatarUrl,euCardFace} from '../core/euchre-art.js';
import {CE_AVATARS,ceArtUrl} from '../core/crazy-eights-art.js';
import {verifyEuchreArt,euArtBudget} from '../scripts/euchre-art-publish.mjs';
test('EU-2 source PNG inventory and exact blob integrity',async()=>{assert.equal(await verifyEuchreArt(resolve(import.meta.dirname,'..')),EU_ART_BYTES);assert.ok(EU_ART_BYTES<=euArtBudget);assert.ok(euArtUrl('euchre-wallpaper.png').endsWith('/euchre-wallpaper.png'));assert.throws(()=>euArtUrl('../a'));assert.ok(Object.isFrozen(EU_ART));});
test('EU-2 shares canonical Crazy Eights avatars without duplication',()=>{assert.equal(EU_AVATARS,CE_AVATARS);for(const name of EU_AVATARS)assert.equal(euAvatarUrl(name),ceArtUrl(name));assert.throws(()=>euAvatarUrl('avatars/frame-gold.png'));});
test('EU-2 all 24 physical cards have dynamic rank and canonical face/pip',()=>{const deck=EU_RANKS.flatMap(rank=>EU_SUITS.map(suit=>euCardFace(rank,suit)));assert.equal(new Set(deck.map(c=>c.rank+c.suit)).size,24);for(const c of deck){assert.equal(c.background,ceArtUrl('cards/card-face-template.png'));assert.equal(c.pip,ceArtUrl('suits/suit-'+c.suit+'.png'));}assert.throws(()=>euCardFace('8','clubs'));assert.throws(()=>euCardFace('A','../clubs'));});
