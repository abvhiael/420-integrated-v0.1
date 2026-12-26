import {mountLocalPotopoly} from './potopoly-local-ui.js';
import {PT_TOKENS,potopolyAsset} from './potopoly-art.js';
// Retain historical inventory API for existing tests and artwork consumers.
export const previewActions=Object.freeze([['roll-dice','Roll dice'],['buy-property','Buy property'],['pay-rent','Pay rent'],['draw-good-karma','Draw Good Karma'],['draw-high-risk','Draw High Risk'],['trade','Trade'],['mortgage','Mortgage'],['unmortgage','Unmortgage'],['collect-money','Collect money'],['end-turn','End turn']]);
export function createPreviewSeats(count=4){if(!Number.isInteger(count)||count<2||count>6)throw RangeError('Seat count');return Array.from({length:count},(_,i)=>({name:'Player '+(i+1),token:i}));}
export const mountPotopoly=mountLocalPotopoly;
if(typeof document!=='undefined'){const root=document.querySelector('#pt-shell');if(root)mountPotopoly(root);}
