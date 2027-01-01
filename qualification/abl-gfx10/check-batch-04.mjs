import fs from 'node:fs'
import assert from 'node:assert/strict'
import {createHash} from 'node:crypto'
import {resolveScene} from '../../bong-goggles/web/assets/games/a-buds-life/cards/good-karma/resolve-scene.mjs'
const base='bong-goggles/web/assets/games/a-buds-life/'
const read=p=>JSON.parse(fs.readFileSync(p))
const batch=read('qualification/abl-gfx10/batch-04.json')
const seen=new Set()
let count=0
for(const item of batch.records){
 const r=read(base+item.recipe), registry=read(base+r.registry)
 assert.equal(new Set(registry.map(a=>a.characterId)).size,12)
 assert.equal(new Set(registry.map(a=>a.stage)).size,6)
 const identities=new Set()
 for(const actor of registry){
  const player={characterId:actor.characterId,stage:actor.stage}
  const plan=resolveScene(r,registry,player)
  identities.add([plan.characterId,plan.stage].join('/'))
  assert.equal(plan.layers.find(l=>l.z===40).path,actor.path)
  assert.equal(plan.layers.find(l=>l.z!==40).path,r.counterpart.path)
  assert.equal(resolveScene(r,registry,player,null).layers.length,1)
  for(const obj of [plan.background,...plan.layers,plan.face]){
   if(seen.has(obj.path))continue
   const bytes=fs.readFileSync(base+obj.path)
   assert.equal(createHash('sha256').update(bytes).digest('hex'),obj.sha256,obj.path)
   seen.add(obj.path)
  }
  player.stage='changed'
  assert.equal(plan.stage,actor.stage)
  count++
 }
 assert.equal(identities.size,72)
 assert.throws(()=>resolveScene(r,registry,{}))
}
assert.equal(count,288)
console.log({count,assets:seen.size})
assert.equal(seen.size,84)
