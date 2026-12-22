// Trusted boundary: only the acting seat's holdings, public activity and legal actions.
import {tile,WINDS} from './mahjong-wall.js';
import {legalMatchActions} from './mahjong-parity.js';
export function computerObservation(s,seat){
 const h=s.hand,p=h.players[seat],face=id=>tile(id).face;
 return {seat,seatWind:WINDS[(seat-h.dealer+4)%4],roundWind:h.roundWind,remaining:h.tail-h.head,hand:p.hand.slice(),melds:p.melds.map(m=>({kind:m.kind,ids:m.ids.slice()})),bonuses:p.bonuses.slice(),players:h.players.map((q,i)=>({seat:i,concealedCount:q.hand.length,bonuses:q.bonuses.map(face),melds:q.melds.map(m=>({kind:m.kind,faces:m.ids.map(face)}))})),discards:h.discards.map(d=>({seat:d.seat,face:face(d.id),claimed:d.claimedBy!==null})),claim:h.window?{face:face(h.window.id),from:h.window.from,kind:h.window.kind}:null,actions:legalMatchActions(s,seat).map(command=>({command,kind:command.type==='claim'?h.window.choices[seat][command.choice].kind:command.type,ids:command.type==='claim'?h.window.choices[seat][command.choice].ids.slice():command.ids?.slice()??(command.id?[command.id]:[])}))};
}
