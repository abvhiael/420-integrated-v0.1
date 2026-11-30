import {escapeHtml as esc} from './design-system.js';
import {renderGameAccountPanel} from './account-identity.js';
import {BOARD_ART} from './checkers-art.js';
import {renderCheckersPlayers} from './checkers-players.js';
import {checkersPreviewState} from './checkers-board.js';
import {checkersPracticeSetup} from './checkers-practice.js';
import {CHECKERS_PROTOCOL} from './checkers-protocol.js';
const screens=['intro','rules','play','setup','table','results','history','rematch'];
const labels={intro:'Overview',rules:'Rules',play:'Play',setup:'Opponents',table:'Game table',results:'Results',history:'History',rematch:'Rematch'};
const rules='Two players, twelve pieces each, dark squares only. Black moves first. Men move and capture forward; kings move and capture in both directions. Captures and continued jumps are compulsory. Reaching the king row during a jump ends the turn. No flying kings. Victory by removing all opposing pieces or leaving no legal moves. Draws by agreement, threefold repetition or 80 quiet completed half-turns.';
export function renderCheckersFoundation({screen='intro',accountIdentityState=null,accountIdentityEnabled=false,checkersEnabled=false}={}){
 if(!screens.includes(screen))throw Error('Invalid Checkers screen');
 const nav=screens.map(s=>'<a data-route="classic-game" href="/games/checkers'+(s==='intro'?'':'/'+s)+'" aria-current="'+(s===screen?'page':'false')+'">'+labels[s]+'</a>').join('');
 const message=screen==='rules'?rules:screen==='intro'?'Standard North American Checkers. Custom emerald and gold artwork.':screen==='history'?'No Checkers match history is available before release.':'Play Computer or local two-player Checkers. Online matches remain release-gated.';
 return '<section class="ck-foundation" data-game-screen="'+screen+'" aria-label="Checkers"><a href="/games" data-route="games">← All Games</a><h2>Checkers</h2><nav aria-label="Checkers screens">'+nav+'</nav><p class="games-game-page__notice" role="status">'+(checkersEnabled?'Local practice · Restricted authenticated multiplayer':'Local practice · Online Gameplay not released')+'</p><p>'+esc(message)+'</p>'+(['intro','setup','play','table'].includes(screen)?checkersPracticeSetup():'')+'<div class="ck-art-preview"><div class="ck-board-host" data-ck-preview><img src="'+BOARD_ART+'" alt="Approved coordinate-labelled Checkers board"></div>'+renderCheckersPlayers(checkersPreviewState(),{preview:true})+'</div><p>State protocol: '+CHECKERS_PROTOCOL+' · Zero-wager game · Wallet optional</p>'+renderGameAccountPanel(accountIdentityState,{enabled:accountIdentityEnabled})+'<p><a href="/games/rooms/checkers" data-route="classic-rooms">Checkers multiplayer rooms</a> '+(checkersEnabled?'<a href="/account/games">My Games</a>':'(no Checkers match start)')+'</p></section>';
}
