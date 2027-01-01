// BAC-02: artwork registry only; no gameplay or release activation.
export const BAC_ART_ROOT='/assets/games/baccarat/';
export const BAC_SUITS=Object.freeze(['clubs','diamonds','hearts','spades']);
export const BAC_RANKS=Object.freeze(['a','2','3','4','5','6','7','8','9','10','j','q','k']);
export const BAC_BACKS=Object.freeze(['anarchy','black-cat','black-gold','blue','checkerboard','green','purple','red']);
export const BAC_TABLES=Object.freeze(['green','red','purple','blue','black']);
export const BAC_AVATARS=Object.freeze(['catastrophe-jack','racket-raccoon','skunky-brewster','prickly-pete','possum-malone','fox-mulderp','marigold-marten','molasses-mortimer','benny-beaver','buddy-badger','ophelia-opossum','raven-rick','owley-oates','goggles-hare','buck-cedar','bruin-bear','grayfang-wolf','frog-bogart','viper-vinny','greengo','bulldog-butch','goat-gordie','porkchop-pete','sly-marten','mystery-guest'].map((n,i)=>'avatars/avatar-'+String(i+1).padStart(2,'0')+'-'+n+'.png'));
const paths=(dir,names)=>names.split(' ').map(n=>dir+'/'+n+'.png');
export const BAC_SOURCE_NAMES=Object.freeze([
 'baccarat-logo.png','baccarat-wallpaper.png',...BAC_AVATARS,
 ...BAC_SUITS.flatMap(s=>BAC_RANKS.map(r=>'cards/card-'+s+'-'+r+'.png')),
 ...BAC_BACKS.map(b=>'cards/card-back-'+b+'.png'),
 ...paths('buttons','button-banker button-bet-stepper button-clear-bets button-confirm-selection button-deal button-game-info button-invite-friends button-max-bet button-player button-rebet button-repeat-bet button-return-to-games button-rules button-settings button-statistics button-table-lobby button-tables button-tie button-tournaments button-undo'),
 ...paths('panels','panel-felt-small-green panel-pill-purple panel-pill-red panel-plaque-brown panel-plaque-dark panel-sidebar-tall panel-table-main'),
 ...[1,5,10,25,50,100,500].map(n=>'chips/chip-'+n+'.png'),
 ...paths('history','history-grid history-marker-banker history-marker-player history-marker-tie history-ring-blue history-ring-green history-ring-red history-ring-yellow'),
 ...paths('outcomes','outcome-banker-wins outcome-natural-8 outcome-natural-9 outcome-player-wins outcome-tie'),
 ...paths('decor','decor-anarchy-graffiti decor-ashtray decor-bottle-cannabis decor-cannabis-leaf decor-card-stack decor-curtain-swags decor-dice decor-jar-bud decor-lighter decor-nameplate-wood decor-neon-cat-sign decor-punto-banco-sign decor-rose decor-service-bell decor-table-lamp-red decor-wall-lamp decor-whiskey-glass'),
 ...paths('icons','icon-cannabis-round icon-chat-round icon-chat-square icon-club icon-diamond icon-fullscreen-round icon-heart icon-help-round icon-help-square icon-info-round icon-mail-round icon-mail-square icon-players-round icon-settings-round icon-sound-off-round icon-sound-off-square icon-sound-on-round icon-sound-on-square icon-spade icon-stats-round icon-trophy-round')
].sort());
export const BAC_RUNTIME_NAMES=Object.freeze([...BAC_SOURCE_NAMES,...BAC_TABLES.map(c=>'tables/felt-'+c+'.png')].sort());
const allowed=new Set(BAC_RUNTIME_NAMES);
export function baccaratArt(name){if(typeof name!=='string'||!allowed.has(name))throw Error('Unknown Baccarat artwork');return BAC_ART_ROOT+name;}
export function baccaratCardPath(suit,rank){if(!BAC_SUITS.includes(suit)||!BAC_RANKS.includes(rank))throw Error('Invalid card');return baccaratArt('cards/card-'+suit+'-'+rank+'.png');}
export function baccaratBackPath(back){if(!BAC_BACKS.includes(back))throw Error('Invalid back');return baccaratArt('cards/card-back-'+back+'.png');}
export function baccaratAvatarPath(index){if(!Number.isInteger(index)||index<1||index>25)throw Error('Invalid avatar');return baccaratArt(BAC_AVATARS[index-1]);}
export function baccaratTablePath(colour){if(!BAC_TABLES.includes(colour))throw Error('Invalid felt');return baccaratArt('tables/felt-'+colour+'.png');}
