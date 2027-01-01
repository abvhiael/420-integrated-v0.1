// All paths are relative to the A Bud's Life asset root. Store the returned
// plan with the history event, including hashes, instead of resolving it again.
export function resolveScene(recipe, registry, player, counterpart = recipe.counterpart) {
  const {characterId,stage}=player
  const pose=recipe.pose
  const actor=registry.find(a=>a.characterId===characterId && a.stage===stage && a.pose===pose)
  if(!actor) throw new Error('Unregistered character, stage or pose')
  const slots=[[actor,recipe.playerSlot]]
  if(counterpart) slots.push([counterpart,recipe.counterpartSlot])
  const layers=slots.map(([asset,slot])=>{
    const [x,y]=slot.anchor
    const [ax,ay]=asset.ground
    const [l,t,r,b]=asset.bounds
    const scale=slot.height*1080*asset.scalePerHeight
    const left=Math.round(x*1920-ax*scale),top=Math.round(y*1080-ay*scale)
    const box=[left+l*scale,top+t*scale,left+r*scale,top+b*scale]
    if(!(box[0]>=0 && box[1]>=0 && box[2]<=1920 && box[3]<=1080)) throw new Error('Clipped layer')
    return {...asset,left,top,scale,box,z:slot.z,shadowAt:[x*1920,y*1080]}
  }).sort((a,b)=>a.z-b.z)
  return structuredClone({cardId:recipe.cardId,characterId,stage,pose,background:recipe.background,
    layers,face:recipe.face,window:recipe.window,copy:recipe.copy})
}
