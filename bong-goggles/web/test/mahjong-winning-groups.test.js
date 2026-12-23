import test from 'node:test';
import assert from 'node:assert/strict';
import {groupWinningTiles,sortDeclaredMelds} from '../core/mahjong-winning-groups.js';
const ts=fs=>fs.map((face,i)=>({face,winning:i===0}));
const result=(fs,melds=[],awards=[],outcome='Self-draw')=>({winningTiles:ts(fs),melds,explanation:{outcome,awards:awards.map(id=>({id}))}});
function check(r,kinds){const before=JSON.stringify(r),groups=groupWinningTiles(r);assert.deepEqual(groups.map(g=>g.kind),kinds);assert.deepEqual(groups.flatMap(g=>g.tiles).map(t=>JSON.stringify(t)).sort(),r.winningTiles.map(t=>JSON.stringify(t)).sort());assert.equal(JSON.stringify(r),before);return groups;}
test('mixed standard win splits actual chows, pungs, pair, and keeps winning marker',()=>{
 const r=result(['dragon-red','wan-3','bamboo-5','wan-1','dragon-red','circle-7','bamboo-3','dragon-red','wan-2','circle-7','bamboo-4','wind-east','wind-east','wind-east']);
 const g=check(r,['chow','chow','pung','pung','pair']);assert.deepEqual(g[0].tiles.map(t=>t.face),['wan-1','wan-2','wan-3']);assert.equal(g.flatMap(g=>g.tiles).filter(t=>t.winning).length,1);
});
test('declared kong and chow remain distinct; declared sets are not duplicated',()=>{
 const m=[{kind:'concealed-kong',tiles:Array(4).fill('dragon-red')},{kind:'chow',tiles:['circle-3','circle-1','circle-2']}],r=result(['wan-4','wan-3','wan-2','bamboo-8','bamboo-8','bamboo-8','wind-south','wind-south'],m);
 check(r,['chow','pung','pair']);assert.deepEqual(sortDeclaredMelds(m).map(x=>[x.kind,x.tiles.length]),[['chow',3],['concealed-kong',4]]);assert.deepEqual(sortDeclaredMelds(m)[0].tiles,['circle-1','circle-2','circle-3']);
});
test('ambiguous seven pairs versus sequences follows recorded structural award',()=>{
 const fs=Array.from({length:7},(_,i)=>['wan-'+(i+1),'wan-'+(i+1)]).flat();
 check(result(fs,[],['seven-pairs']),Array(7).fill('pair'));check(result(fs,[],['all-chows']),['chow','chow','chow','chow','pair']);
});
test('thirteen orphans has a separate pair and twelve singletons',()=>{
 const fs=['wan-1','wan-9','bamboo-1','bamboo-9','circle-1','circle-9','wind-east','wind-south','wind-west','wind-north','dragon-red','dragon-green','dragon-white','dragon-white'];
 const g=check(result(fs,[],['thirteen-orphans']),['orphans','pair']);assert.equal(g[0].tiles.length,12);
});
test('Great Flowers is not falsely represented as a standard winning shape',()=>check(result(['wan-3','wan-1'],[],['great-flowers'],'Great Flowers'),['tiles']));
