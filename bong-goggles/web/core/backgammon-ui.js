import {renderGameAccountPanel} from './account-identity.js';
export const BACKGAMMON_ID='backgammon';
export function renderBackgammonFoundation({accountIdentityState=null,accountIdentityEnabled=false}={}){
 return '<section class="games-game-page" data-game-id="backgammon"><p><a href="/games" data-route="games">← All Games</a></p><h2>Backgammon</h2><p>Two players · 15 checkers each · 24 points</p><p role="status">Gameplay is not yet released. Anonymous local play and 420ID multiplayer are planned for the qualified release.</p><p><a href="/games/rooms/backgammon" data-route="classic-rooms">Backgammon lobbies</a></p><button type="button" disabled>Play</button></section>'+renderGameAccountPanel(accountIdentityState,{enabled:accountIdentityEnabled});
}
export function backgammonSessionMatches(session,id){return typeof id==='string'&&/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/.test(id)&&session?.gameId===BACKGAMMON_ID&&session.id===id;}
