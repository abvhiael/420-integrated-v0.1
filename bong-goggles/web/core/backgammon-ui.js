import {renderGameAccountPanel} from './account-identity.js';
import {classicGameById} from './classics.js';
import {renderSharedGameScreen} from './shared-game-ui.js';
export const BACKGAMMON_ID='backgammon';
export function renderBackgammonFoundation({screen='intro',accountIdentityState=null,accountIdentityEnabled=false,backgammonEnabled=false}={}){
 return '<section class="games-game-page" data-game-id="backgammon"><p><a href="/games" data-route="games">← All Games</a></p><h2>Backgammon</h2><p>Two players · 15 checkers each · 24 points</p><p class="games-game-page__notice" role="status">'+(backgammonEnabled?'Playable · 420ID. Create a room or resume a match; human and computer opponents available.':'Gameplay is not yet released. Anonymous local play and 420ID multiplayer are planned for the qualified release.')+'</p><p><a href="/games/rooms/backgammon" data-route="classic-rooms">'+(backgammonEnabled?'Play Backgammon':'Backgammon lobbies')+'</a></p><p>Zero-wager game. A wallet is not required to browse.</p></section>'+renderGameAccountPanel(accountIdentityState,{enabled:accountIdentityEnabled})+renderSharedGameScreen({game:classicGameById(BACKGAMMON_ID),screen,view:null});
}
export function backgammonSessionMatches(session,id){return typeof id==='string'&&/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/.test(id)&&session?.gameId===BACKGAMMON_ID&&session.id===id;}
