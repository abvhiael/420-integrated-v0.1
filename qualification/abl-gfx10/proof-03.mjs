import fs from 'node:fs'
import {execFileSync} from 'node:child_process'
import {resolveScene} from '../../bong-goggles/web/assets/games/a-buds-life/cards/good-karma/resolve-scene.mjs'
const base='bong-goggles/web/assets/games/a-buds-life/'
const read=p=>JSON.parse(fs.readFileSync(p))
const batch=read('qualification/abl-gfx10/batch-03.json')
const preview=[]
for(const player of [{characterId:'racket-raccoon',stage:'germination'},{characterId:'buddy-badger',stage:'flowering'}]){
 for(const item of batch.records){
 const r=read(base+item.recipe),plan=resolveScene(r,read(base+r.registry),player)
 const args=[base+plan.background.path]
 for(const l of plan.layers){
 const [x,y]=l.shadowAt
 args.push('(','-size','1920x1080','xc:none','-fill','#20120d66','-draw',`ellipse ${x},${y} ${(l.box[2]-l.box[0])*.28},13 0,360`,'-blur','0x6',')','-geometry','+0+0','-composite','(',base+l.path,'-resize',l.scale*100+'%',')','-geometry',[l.left,l.top].map(v=>v<0?v:'+'+v).join(''),'-composite')
 }
 const out='/tmp/gk-proof-'+preview.length+'.png'
 execFileSync('convert',[...args,'-resize','762x437^','-gravity','center','-extent','762x437','-gravity','NorthWest','-background','none','-extent','1024x1536-128-455',base+plan.face.path,'-geometry','+0+0','-composite','-resize','360x540',out])
 preview.push(out)
 }}
execFileSync('montage',[...preview,'-tile','4x2','-geometry','+4+4','-background','#e9dfc6','qualification/abl-gfx10/review/player-swap-03.jpg'])
