import {normalizeCheckersState} from './checkers-protocol.js';
import {playerAvatar} from './checkers-art.js';
import {escapeHtml as esc} from './design-system.js';

// Presentation only: all game facts come from the confirmed public projection.
export function checkersPlayerSummary(raw,color){
 const state=normalizeCheckersState(raw);
 if(!state||!['red','black'].includes(color))throw Error('Invalid Checkers player summary');
 const p=color==='red'?'r':'b';
 const men=state.board.filter(x=>x===p).length,kings=state.board.filter(x=>x===p.toUpperCase()).length;
 return Object.freeze({color,men,kings,remaining:men+kings,capturedByOpponent:12-men-kings,
 status:state.phase==='finished'?(state.winner===null?'draw':state.winner===color?'winner':'defeated'):state.turn===color?'active':'waiting',
 continuation:state.phase==='active'&&state.turn===color&&state.continuation!==null});
}
export function renderCheckersPlayers(raw,{players={},viewer=null,preview=false}={}){
 if(viewer!==null&&!['red','black'].includes(viewer))throw Error('Invalid viewer');
 return '<div class="ck-player-panels" aria-label="Checkers players">'+['black','red'].map(color=>{
 const s=checkersPlayerSummary(raw,color),p=players[color]||{};
 const name=typeof p.name==='string'&&p.name.trim()?p.name:color==='black'?'Black':'Red';
 const connection=preview?'Artwork preview':p.connection==='connected'?'Connected':p.connection==='disconnected'?'Disconnected':'Connection unknown';
 const role=preview?'Preview':viewer===null?'Player':viewer===color?'You':'Opponent';
 const label={active:'To move',waiting:'Waiting',winner:'Winner',defeated:'Defeated',draw:'Draw'}[s.status];
 const difficulty=['Easy','Medium','Hard'].includes(p.difficulty)&&p.kind==='computer'?' · '+p.difficulty:'';
 return '<section class="ck-player-panel" data-ck-color="'+color+'" data-ck-status="'+s.status+'"><img src="'+playerAvatar(color)+'" alt=""><div><h3>'+esc(name)+'</h3><p>'+role+' · '+color+esc(difficulty)+'</p><p role="status">'+label+(s.continuation?' · Continue jumping':'')+' · '+connection+'</p><dl><div><dt>Remaining</dt><dd>'+s.remaining+'</dd></div><div><dt>Men</dt><dd>'+s.men+'</dd></div><div><dt>Kings</dt><dd>'+s.kings+'</dd></div><div><dt>Lost</dt><dd>'+s.capturedByOpponent+'</dd></div></dl></div></section>';
 }).join('')+'</div>';
}
