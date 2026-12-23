// SP-1 artwork only; activation is a separate milestone.
export const SPADES_ART_ROOT='/assets/games/spades/';
export const SPADES_SUITS=Object.freeze(['clubs','diamonds','hearts','spades']);
export const SPADES_RANKS=Object.freeze(['a','2','3','4','5','6','7','8','9','10','j','q','k']);
export const SPADES_LOGO=SPADES_ART_ROOT+'spades-logo.png';
export const SPADES_WALLPAPER=SPADES_ART_ROOT+'spades-wallpaper.png';
export const SPADES_BACK=SPADES_ART_ROOT+'card-back.png';
export const SPADES_TABLE_MAT=SPADES_ART_ROOT+'ui/table-mat-red.png';
export const SPADES_PLAYER_PANEL=SPADES_ART_ROOT+'ui/player-panel-dynamic.png';
export function spadesCardPath(suit,rank){
 if(!SPADES_SUITS.includes(suit)||!SPADES_RANKS.includes(rank))throw Error('Invalid Spades card identity');
 return SPADES_ART_ROOT+'card-'+suit+'-'+rank+'.png';
}
