import {bindCribbageRoomStart as b} from './classic-cribbage-multiplayer.js';
import {bindLabyrinthRoomStart} from './labyrinth-room-start.js';
// Account classic-room form wiring; controller owns validation and server state.
import {ROOM_LIMITS} from './classic-rooms.js';
export function bindClassicRoomsDom(root,classicRoomsController,{isSurface,onRefresh,onRouteChange,history,isCurrentRoom,roomGameId}){
 if(!isSurface||!classicRoomsController?.client.enabled)return;
 root.querySelector('[data-classic-room-refresh]')?.addEventListener('click',()=>void onRefresh());
 b(root,classicRoomsController,{history,onRouteChange,onRefresh});
 bindLabyrinthRoomStart(root,classicRoomsController,{history,onRouteChange,onRefresh,isCurrentRoom});
 const create=root.querySelector('[data-classic-room-create]');
 if(create){
  const fixedGame=roomGameId==='labyrinth-cribbage'?'labyrinth-cribbage':null;
  const checkersGame=roomGameId==='checkers'?'checkers':null;
  const syncSeats=()=>{
   const game=fixedGame??checkersGame??create.elements.namedItem('gameId')?.value,range=ROOM_LIMITS[game];
   const select=create.elements.namedItem('seatCount');
   if(!select||!range)return;
   for(const option of select.options){
    option.hidden=game==='cribbage'&&Number(option.value)===3;
    option.disabled=option.hidden||Number(option.value)<range[0]||Number(option.value)>range[1];
   }
   if(select.selectedOptions[0]?.disabled)select.value=String(range[0]);
   const options=create.querySelector('[data-labyrinth-room-format]');
   if(options){options.hidden=!(game==='labyrinth-cribbage'&&Number(select.value)===4);}
   const dm=create.querySelector('[data-dm-room-format]');
   if(dm){dm.hidden=game!=='dominoes';const scoring=create.elements.namedItem('dmScoring');scoring.options[1].disabled=Number(select.value)!==4;if(scoring.options[1].disabled)scoring.value='individual';}
   const go=create.querySelector('[data-go-room-format]');if(go)go.hidden=game!=='go';
   const gf=create.querySelector('[data-gf-room-format]');if(gf)gf.hidden=game!=='go-fish';
   const rs=create.querySelector('[data-rs-room-format]');if(rs)rs.hidden=game!=='rollin-stoned';
   const bg=create.querySelector('[data-bg-room-format]');if(bg)bg.hidden=game!=='backgammon';
   if(game!=='labyrinth-cribbage')create.elements.namedItem('format').value='partnerships';
  };
  create.elements.namedItem('gameId')?.addEventListener('change',syncSeats);
  create.elements.namedItem('seatCount')?.addEventListener('change',syncSeats);syncSeats();
  create.addEventListener('submit',async event=>{
   event.preventDefault();const data=new FormData(create);
   const gameId=fixedGame??data.get('gameId');
   if(checkersGame&&gameId!==checkersGame)return;
   try{
    const next=await classicRoomsController.act('create',{
     gameId,visibility:data.get('visibility'),
     seatCount:Number(data.get('seatCount')),
     format:gameId==='labyrinth-cribbage'&&Number(data.get('seatCount'))===4?data.get('format'):gameId==='go'?data.get('goFormat'):gameId==='go-fish'?data.get('gfFormat'):gameId==='rollin-stoned'?data.get('rsFormat'):gameId==='backgammon'?data.get('bgFormat'):gameId==='dominoes'?[data.get('dmVariant'),data.get('dmScoring'),data.get('dmTarget')].join(':'):''
    });
    if(next.status==='ready'&&next.selected?.id&&next.selected.gameId===gameId){
     history.pushState({},'','/games/rooms/'+next.selected.id);
     onRouteChange();
    }
   }catch{ /* controller supplies a visible, bounded error notice */ }
  });
 }
 for(const form of root.querySelectorAll('[data-classic-room-action]'))form.addEventListener('submit',event=>{
  event.preventDefault();const data=new FormData(form);
  void classicRoomsController.act(form.dataset.classicRoomAction,{
   seat:Number(form.dataset.roomSeat),target:data.get('target')??null,
   difficulty:data.get('difficulty')??null
  }).catch(()=>{ /* already displayed by controller */ });
 });
}
