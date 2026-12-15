import {renderGoFishTabletop} from './go-fish-tabletop.js';
import {GF_SUITS,GF_RANKS} from './go-fish-art.js';
export function goFishPreviewState(count=4){
 if(![2,3,4].includes(count))throw new RangeError('Preview seat count');
 const names=['Blaze','Casey','Sloth','Sparky'];
 const hand=GF_SUITS.flatMap(suit=>GF_RANKS.slice(0,2).map(rank=>({suit,rank}))).slice(0,count===2?7:5);
 return {localPlayerId:'0',turnPlayerId:'0',pondCount:52-hand.length*count-4,banner:'Tabletop preview — gameplay not yet released',players:names.slice(0,count).map((name,i)=>({id:String(i),name,avatar:name.toLowerCase(),connected:true,cardCount:hand.length,books:i===1?['king']:[],...(i===0?{hand}:{})})),messages:[]};
}
export function bindGoFishPreview(root){
 const host=root.querySelector('[data-gf-preview]');if(!host)return;
 const select=host.querySelector('select'),table=host.querySelector('[data-gf-table]');
 if(!select||!table)return;
 const draw=()=>renderGoFishTabletop(table,goFishPreviewState(Number(select.value)));
 select.addEventListener('change',draw);draw();
}
