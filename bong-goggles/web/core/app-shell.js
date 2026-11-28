import {renderSaladRecovery} from './word-salad-runtime.js';
import {renderChessSocial} from './chess-social.js';
import {navigationItems,resolveRoute,routeAccess} from './routes.js';
import {card,emptyState,canonicalHandoffs,escapeHtml,skeleton} from './design-system.js';
import {renderProfileView,renderRelationshipLists} from './profile-ui.js';
import {renderComposer,renderFeed,renderStories} from './feed-ui.js';
import {renderCommunityRoute} from './community-ui.js';
import {renderMessagingRoute} from './messaging-ui.js';
import {renderDiscoveryRoute} from './discovery-ui.js';
import {renderGamesRoute,renderClassicGamePage} from './games-ui.js';
import {renderOperationsRoute} from './operations-ui.js';
import {renderSettingsRoute} from './settings-ui.js';
import {NAV_LABELS,topNavigation,profileSummary,welcomeHero,communityRail,ecosystemRail,appIcon} from './dashboard-ui.js';
import {renderClassicsRoute} from './classics-ui.js';
import {renderChaosOnline} from './chaos-online.js';
import {renderAccountSocial,renderHomeAccountSocial} from './account-social.js';
import {renderAccountExtra} from './account-extras.js';
import {renderAccountXP} from './account-xp.js';
import {renderAccountMonetization} from './account-monetization.js';
import {renderClassicRooms} from './classic-rooms.js';
import {renderAccountHeader} from './account-identity.js';
function navMarkup(items,activeId,placement){return `<nav class="app-nav app-nav--${placement}" aria-label="${placement==='mobile'?'Primary mobile':'Primary'}">${items.map(item=>`<a href="${item.path}" data-route="${item.id}" aria-current="${item.id===activeId?'page':'false'}" class="app-nav__item ${item.access.allowed?'':'is-locked'}"><span aria-hidden="true">${escapeHtml(item.icon)}</span><span>${escapeHtml(NAV_LABELS[item.id]??item.label)}</span></a>`).join('')}</nav>`;}
// Public status is safe to render even when the account projection is unavailable.
 // Private history and invitations still require a matching verified subject.
function renderAccountChessStatus(state,account){
 if(!state||state.status==='disabled')return '';
 if(state.status!=='ready')return renderChessSocial(state);
 if(account?.status==='ready'&&account.profile?.subject&&account.profile.subject===state.viewer)return renderChessSocial(state);
 return renderChessSocial({status:'unavailable',notice:'Chess account verification unavailable. Private history is hidden.'});
}
function routePlaceholder(route,access,{profileProjection=null,relationshipProjection=null,relationshipCollection=null,viewer=null,walletView=null,feedProjection=null,storyProjection=null,publication=null,upload=null,communityProjection=null,messagingProjection=null,discoveryProjection=null,gamesProjection=null,notificationsProjection=null,rewardsProjection=null,safetyProjection=null,viewPreferences=null,walletSettingsUrl=null,notificationsSettingsUrl=null,accountSocialState=null,accountSocialEnabled=false,accountIdentityState=null,accountIdentityEnabled=false,classicRoomsState=null,classicRoomsEnabled=false,classicCommunicationsState=null,accountMessagesState=null,accountGamesState=null,accountMessagingEnabled=false,accountGamesEnabled=false,accountXPState=null,accountXPEnabled=false,accountMonetizationState=null,accountMonetizationEnabled=false,chaosGame=null,chaosRevealed=false,chaosError=null,chaosRepairCue=null,chaosEffects=null,chaosSaveInfo=null,online=null,cribbageState=null,labyrinthState=null,chessState=null,saladState=null}={}){
 if(route.id==='home'&&!accountSocialEnabled)return `<div class="home-surface">${welcomeHero()}${renderStories({items:storyProjection??[]})}${renderComposer({walletView,publication,upload})}${renderFeed({page:feedProjection})}</div>`;
 if(route.id==='home')return `<div class="home-surface">${welcomeHero()}
  ${renderHomeAccountSocial(accountSocialState,{enabled:accountSocialEnabled})}
  <details class="home-canonical" aria-label="Blockchain publishing and indexed feed">
   <summary><span><strong>Blockchain publishing &amp; indexed feed</strong><small>Separate from the off-chain community · 420Wallet approval and qualified chain/indexer required</small></span></summary>
   <div class="home-canonical__body">
    <p class="home-canonical__notice">This is a separate blockchain-backed publishing system. Off-chain community posts are not submitted to the chain or copied into this feed.</p>
    ${renderStories({items:storyProjection??[]})}
    ${renderComposer({walletView,publication,upload})}
    ${renderFeed({page:feedProjection,title:'Blockchain feed'})}
   </div>
  </details>
 </div>`;
 if(route.id==='discover')return renderDiscoveryRoute({projection:discoveryProjection,walletView});
 if(route.id==='social')return renderAccountSocial(accountSocialState,{enabled:accountSocialEnabled})+(accountSocialEnabled?renderAccountChessStatus(chessState?.social,accountSocialState):'');
 if(route.id==='account-messages')return renderAccountExtra('messages',accountMessagesState,{enabled:accountMessagingEnabled});
 if(route.id==='account-games')return renderAccountExtra('games',accountGamesState,{enabled:accountGamesEnabled})+(accountGamesEnabled?renderAccountChessStatus(chessState?.social,accountIdentityState):'');
 if(route.id==='account-xp')return renderAccountXP(accountXPState,{enabled:accountXPEnabled});
 if(route.id==='account-monetization')return renderAccountMonetization(accountMonetizationState,{enabled:accountMonetizationEnabled});
 if(route.id==='settings')return renderSettingsRoute({walletView,preferences:viewPreferences,walletUrl:walletSettingsUrl,notificationsUrl:notificationsSettingsUrl,accountSocialState,accountSocialEnabled});
 if(['notifications','rewards','safety'].includes(route.id)){if(!access.allowed)return card({title:`${route.label} require 420Wallet`,body:emptyState({title:'Wallet or supported network required',message:'Connect 420Wallet on the configured network to view account-scoped records.'})});return renderOperationsRoute({kind:route.id,projection:route.id==='notifications'?notificationsProjection:route.id==='rewards'?rewardsProjection:safetyProjection,viewer,walletView});}
 if(route.id==='chaos-game')return route.path.endsWith('/practice')?renderClassicsRoute({pathname:route.path,game:chaosGame,revealed:chaosRevealed,error:chaosError,feedback:chaosRepairCue,effects:chaosEffects,saveInfo:chaosSaveInfo}):renderChaosOnline(online);
 if(route.id==='classics')return renderClassicsRoute({pathname:route.path});
 if(route.id==='classic-rooms'||route.id==='classic-room')return renderClassicRooms(classicRoomsState,{enabled:classicRoomsEnabled,roomId:route.roomId??null,roomGameId:route.roomGameId??null,live:classicCommunicationsState,chessEnabled:chessState?.status!=='disabled'&&!!chessState,saladEnabled:!!saladState&&saladState.status!=='disabled'});
 if(route.id==='classic-game'&&route.gameId==='scrabble'&&saladState&&saladState.status!=='disabled')return renderSaladRecovery(saladState,route.screen);
 if(route.id==='classic-game')return renderClassicGamePage(route.gameId,{screen:route.screen,cribbageState,labyrinthState,chessState,accountIdentityState,accountIdentityEnabled});
 if(route.id==='games')return renderGamesRoute({projection:gamesProjection,viewer,walletView,accountIdentityState,accountIdentityEnabled});
 if(route.id==='messages'){if(!access.allowed)return card({eyebrow:'Read-only mode',title:'Messages require 420Wallet',body:'<p>Connect 420Wallet on the configured network to access private conversations.</p>'});return renderMessagingRoute({viewer,walletView,projection:messagingProjection});}
 if(['pages','groups','events'].includes(route.id)){const bucket=communityProjection?.[route.id]??null;const detail=communityProjection?.detail?.[route.id]??null;const member=communityProjection?.member??null;const rsvp=communityProjection?.rsvp??null;const blocked=communityProjection?.blocked===true;return renderCommunityRoute({kind:route.id,records:bucket,detail,member,rsvp,viewer,walletView,blocked});}
 if(route.id==='profile')return renderProfileView({profile:profileProjection,relationship:relationshipProjection,viewer,walletView});
 if(route.id==='friends'){if(!access.allowed)return card({eyebrow:'Read-only mode',title:'Friends requires 420Wallet',body:'<p>Connect 420Wallet on the configured network to view account-scoped social graph lists.</p>'});if(!relationshipCollection)return card({eyebrow:'Canonical projection',title:'Friends',body:emptyState({title:'Relationship projection unavailable',message:'The browser will not synthesize friends/followers/following state. A qualified indexer transport must supply the canonical projection.'})});return card({eyebrow:'Canonical social graph',title:'Friends',body:renderRelationshipLists({viewer,relationships:relationshipCollection.relationships??[],profiles:relationshipCollection.profiles??[],list:'friends'})});}
 if(!access.allowed)return card({eyebrow:'Read-only mode',title:`${route.label} requires 420Wallet`,body:'<p>Connect 420Wallet on the configured 420 network to access this area. Public Bong Goggles browsing remains available.</p>'});
 return card({eyebrow:'BG-19 web application',title:route.label,body:emptyState({title:`${route.label} surface ready`,message:'The reusable application shell is active. Feature-specific data and actions are implemented in later BG-19 increments.'})});
}
export function renderApplicationShell(options={}){const {pathname='/',walletView=null,bootstrapState='ready',appOrigin='https://bonggoggles.420integrated.org',walletHref=null,explorerHref=null,announcement=null,profileProjection=null,relationshipProjection=null,relationshipCollection=null,feedProjection=null,storyProjection=null,publication=null,upload=null,communityProjection=null,messagingProjection=null,discoveryProjection=null,gamesProjection=null,notificationsProjection=null,rewardsProjection=null,safetyProjection=null,viewPreferences=null,walletSettingsUrl=null,notificationsSettingsUrl=null,accountSocialState=null,accountSocialEnabled=false,accountIdentityState=null,accountIdentityEnabled=false,classicRoomsState=null,classicRoomsEnabled=false,classicCommunicationsState=null,accountMessagesState=null,accountGamesState=null,accountMessagingEnabled=false,accountGamesEnabled=false,accountXPState=null,accountXPEnabled=false,accountMonetizationState=null,accountMonetizationEnabled=false,chaosGame=null,chaosRevealed=false,chaosError=null,chaosRepairCue=null,chaosEffects=null,chaosSaveInfo=null,online=null,cribbageState=null,labyrinthState=null,chessState=null}=options;
 const route=resolveRoute(pathname);const activeNavId=route.id.startsWith('classic-')?'games':route.id;const navContext={connected:walletView?.connected===true,supportedNetwork:walletView?.supportedNetwork!==false};const access=routeAccess(route,navContext);const nav=navigationItems(navContext);const degraded=bootstrapState==='degraded'||bootstrapState==='unsupported-network';
 const content=bootstrapState==='loading'?card({title:'Loading Bong Goggles',body:skeleton({lines:4})}):route.id==='not-found'?card({title:'Page not found',body:emptyState({title:'404',message:'That Bong Goggles route does not exist.'})}):routePlaceholder(route,access,{...options,viewer:walletView?.account??null});
 const asideMarkup=(route.id==='chaos-game'||(route.id==='classic-game'&&(route.gameId==='cribbage'||route.gameId==='labyrinth-cribbage'||route.gameId==='scrabble'&&options.saladState&&options.saladState.status!=='disabled')))?'':`<aside class="app-rail" aria-label="Community and application status">${communityRail(communityProjection,discoveryProjection)}${card({eyebrow:'Authority',title:'Canonical state',body:`<p>Bong Goggles presents indexed and canonical state. 420Wallet remains the approval boundary for writes.</p><dl class="mini-grid"><div><dt>Network</dt><dd>${escapeHtml(walletView?.chainId??'—')}</dd></div><div><dt>Session</dt><dd>${escapeHtml(walletView?.sessionState??'none')}</dd></div></dl>`})}</aside>${ecosystemRail()}`;
 return `<div class="app-shell" data-route="${escapeHtml(route.id)}"><header class="app-header"><a class="brand" href="/" data-route="home" aria-label="Bong Goggles home"><span class="brand__mark" aria-hidden="true">420</span><span class="brand-wordmark"><strong>BONG</strong><small>GOGGLES</small></span></a>${topNavigation(nav,activeNavId)}<a class="dashboard-search" href="/discover" data-route="discover" aria-label="Search Bong Goggles">⌕ <span>Discover &amp; search</span></a><div class="header-state">${renderAccountHeader(accountIdentityState,{enabled:accountIdentityEnabled})}<span class="status">${escapeHtml(bootstrapState)}</span><span class="account-chip" aria-label="420Wallet session">${walletView?.connected?escapeHtml(walletView.account):'read-only'}</span></div></header>${degraded?'<div class="system-banner" role="status">Canonical services are degraded or the active network is unsupported. Write actions remain unavailable.</div>':''}${announcement?`<div class="system-banner system-banner--info" role="status">${escapeHtml(announcement)}</div>`:''}<div class="app-layout"><aside class="app-sidebar">${profileSummary(walletView,profileProjection,walletHref,accountIdentityEnabled?accountIdentityState:null)}${navMarkup(nav,activeNavId,'desktop')}${canonicalHandoffs({walletHref,explorerHref})}<div class="sidebar-ecosystem"><a href="https://420integrated.org/" target="_blank" rel="noopener noreferrer">${appIcon("420Integrated")}<span>420Integrated <small>The cannabis ecosystem</small></span></a></div></aside><main class="app-content" id="main-content" tabindex="-1">${route.id==='home'?'':`<div class="route-heading"><p class="eyebrow">${escapeHtml(route.id==='not-found'?'Navigation':access.mode)}</p><h1>${escapeHtml(NAV_LABELS[route.id]??route.label)}</h1></div>`}${content}</main>${asideMarkup}</div>${navMarkup(nav.filter(item=>['home','games','social','messages','notifications','profile'].includes(item.id)),activeNavId,'mobile')}</div>`;
}
export function navigateWithoutReload(event,{windowObject=window,onNavigate}={}){const anchor=event.target?.closest?.('a[data-route]');if(!anchor)return false;const url=new URL(anchor.href,windowObject.location.href);if(url.origin!==windowObject.location.origin)return false;event.preventDefault();windowObject.history.pushState({},'',url.pathname+url.search+url.hash);onNavigate?.(url.pathname);return true;}
