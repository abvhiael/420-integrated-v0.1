// Game-neutral helpers for imperfect-information trick-taking policies.
export function seatsAfter(seat,tableSize,alreadyPlayed){
  return Array.from({length:tableSize-alreadyPlayed-1},(_,i)=>(seat+i+1)%tableSize);
}
// Marginal allocation model: slots in eligible seats and unobserved non-hand zones.
// This is an approximation, not an assertion of a particular concealed deal.
export function marginalOwnership(card,seats,slots,outside,excluded,fixed,unknown){
  if(fixed?.card===card)return seats.includes(fixed.seat)?1:0;
  if(!unknown.includes(card))return 0;
  let denominator=outside,numerator=0;
  for(let i=0;i<slots.length;i++)if(!excluded[i].has(card)){
    denominator+=slots[i];if(seats.includes(i))numerator+=slots[i];
  }
  return denominator?numerator/denominator:0;
}
export function probabilityAny(probabilities){
  return Math.max(0,Math.min(1,1-probabilities.reduce((safe,p)=>safe*(1-p),1)));
}
