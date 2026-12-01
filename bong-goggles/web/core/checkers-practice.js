import {advanceAchievements,loadDeviceAchievements,saveDeviceAchievements,renderAchievements} from './checkers-achievements.js';
import {mountCheckersBoard} from './checkers-board.js';
import {createPracticeStore,rematchConfig} from './checkers-persistence.js';
import {renderCheckersPlayers} from './checkers-players.js';
import {newLocalCheckers,localActions,localMove,localResign,localAgreeDraw,chooseLocalColor,chooseLocalComputer} from './checkers-local.js';

export function checkersPracticeSetup(){
 return '<section class="ck-practice" data-ck-practice aria-label="Local Checkers"><form data-ck-setup><h3>Start a game</h3><p>Play on this device. No account, wallet, wagers or online results.</p><label>Opponent <select name="mode"><option value="computer">Computer</option><option value="local">Local two-player</option></select></label><label data-ck-difficulty>Difficulty <select name="difficulty"><option value="easy">Easy</option><option value="medium" selected>Medium</option><option value="hard">Hard</option></select></label><label>Player colour <select name="color"><option value="black">Black — moves first</option><option value="red">Red</option><option value="random">Random</option></select></label><button type="submit">Start local game</button></form><label><input type="checkbox" data-ck-sound> Sound effects</label><p role="status" data-ck-practice-status></p><p role="status" data-ck-storage hidden></p><details><summary>Device practice achievements</summary><div data-ck-achievements></div></details><div data-ck-local-table hidden><div class="ck-board-host" data-ck-local-board></div><div data-ck-local-players></div><div class="ck-local-controls"><button type="button" data-ck-restart>Restart game</button><button type="button" data-ck-new>New game</button><button type="button" data-ck-rematch hidden>Rematch</button><label data-ck-reverse-wrap hidden><input type="checkbox" data-ck-reverse> Reverse colours</label><button type="button" data-ck-local-resign>Resign</button><button type="button" data-ck-local-draw>Agree draw</button></div></div></section>';
}
export function createCheckersPractice({win=window,random=Math.random}={}){
 const store=createPracticeStore(win),saved=store.load();
 let {game,config,sound}=saved,progress=saved.achievementProgress||{ids:[],captures:0,behind:false},root=null,board=null,timer=null,epoch=0,audio=null,destroyed=false,storageOK=true;
 const persist=()=>{storageOK=store.save({game,config,sound,achievementProgress:progress});};
 const query=s=>root?.querySelector(s);
 const cancel=()=>{epoch++;if(timer!==null)win.clearTimeout(timer);timer=null;};
 const unmount=()=>{cancel();board?.dispose();board=null;root=null;};
 const humanTurn=()=>game&&game.state.phase==='active'&&(config.mode==='local'||game.state.turn===config.color);
 const tone=(capture=false)=>{
  if(!sound||!audio||audio.state!=='running')return;
  try{const osc=audio.createOscillator(),gain=audio.createGain(),now=audio.currentTime;osc.type='sine';osc.frequency.value=capture?330:520;gain.gain.setValueAtTime(.055,now);gain.gain.exponentialRampToValueAtTime(.001,now+.09);osc.connect(gain);gain.connect(audio.destination);osc.start(now);osc.stop(now+.10);}catch{}
 };
 function schedule(){
  if(timer!==null||destroyed||!root?.isConnected||!game||game.state.phase!=='active'||humanTurn())return;
  const token=epoch,revision=game.state.revision;
  timer=win.setTimeout(()=>{
   timer=null;if(token!==epoch||!root?.isConnected||game.state.revision!==revision||humanTurn())return;
   const move=chooseLocalComputer(game,config.difficulty,random);if(move)apply(move,revision);
  },180);
 }
 function apply(move,revision){
  if(!game||game.state.revision!==revision||!root?.isConnected)return;
  const before=game.state;game=localMove(game,move);
  if(config.mode==='computer'){progress=advanceAchievements(progress,before,game.state,move,game.reason,config.color,config.difficulty==='hard');saveDeviceAchievements(win,progress.ids);}
  persist();tone(Math.abs((move.from>>3)-(move.to>>3))===2);paint();
 }
 function paint(){
  if(!root?.isConnected)return;
  const table=query('[data-ck-local-table]'),form=query('[data-ck-setup]'),status=query('[data-ck-practice-status]');
  form.hidden=!!game;table.hidden=!game;query('[data-ck-sound]').checked=sound;
  const warning=query('[data-ck-storage]');warning.hidden=storageOK;warning.textContent=storageOK?'':'Device storage is unavailable. This game may not survive refresh.';
  const badges=query('[data-ck-achievements]');badges.replaceChildren();renderAchievements(badges,root.ownerDocument,loadDeviceAchievements(win),'Device-only achievements');
  if(!game){status.textContent='Choose your game settings.';return;}
  const s=game.state,local=config.mode==='local',opponent=config.color==='black'?'red':'black';
  status.textContent=s.phase==='finished'?(s.winner?s.winner+' wins':'Draw')+' · '+game.reason:!humanTurn()?'Computer thinking…':s.turn+' to move'+(s.continuation!==null?' · Continue jumping':'');
  const players=local?{[config.color]:{name:'Player 1',connection:'connected'},[opponent]:{name:'Player 2',connection:'connected'}}:{[config.color]:{name:'You',connection:'connected'},[opponent]:{name:'Computer',kind:'computer',difficulty:config.difficulty[0].toUpperCase()+config.difficulty.slice(1),connection:'connected'}};
  query('[data-ck-local-players]').innerHTML=renderCheckersPlayers(s,{players,viewer:local?null:config.color});
  query('[data-ck-local-resign]').disabled=s.phase!=='active';
  query('[data-ck-rematch]').hidden=s.phase!=='finished';query('[data-ck-reverse-wrap]').hidden=s.phase!=='finished';
  query('[data-ck-local-draw]').hidden=!local;query('[data-ck-local-draw]').disabled=s.phase!=='active'||s.continuation!==null;
  const actions=humanTurn()?localActions(game):[];
  // Local hotseat uses the same board, but permits the current colour each turn.
  if(!board)board=mountCheckersBoard(query('[data-ck-local-board]'),{state:s,actions,viewer:config.color,orientation:config.color,localHotseat:local,onMove:(m,revision)=>{if(humanTurn())apply(m,revision);}});
  else board.setState(s,actions);
  schedule();
 }
 function start(settings){
  cancel();board?.dispose();board=null;config=settings;progress={ids:[],captures:0,behind:false};game=newLocalCheckers();persist();paint();
 }
 function confirmReset(message){return !game||game.state.phase==='finished'||win.confirm(message);}
 function bind(container){
  if(destroyed)return false;
  const next=container.querySelector('[data-ck-practice]');
  if(!next){unmount();return false;}
  if(root===next)return true;
  unmount();root=next;
  const form=query('[data-ck-setup]');
  const mode=form.elements.mode;
  const updateMode=()=>{const difficulty=form.elements.difficulty;difficulty.disabled=mode.value==='local';query('[data-ck-difficulty]').hidden=difficulty.disabled;};
  form.addEventListener('change',()=>{updateMode();if(!game){config={...config,mode:mode.value,difficulty:form.elements.difficulty.value,selection:form.elements.color.value,color:form.elements.color.value==='random'?config.color:form.elements.color.value};persist();paint();}});
  if(config){mode.value=config.mode;form.elements.difficulty.value=config.difficulty;form.elements.color.value=config.selection;}
  updateMode();
  form.addEventListener('submit',e=>{e.preventDefault();if(game)return;
   const selection=form.elements.color.value,difficulty=form.elements.difficulty.value,modeValue=mode.value;
   if(!['local','computer'].includes(modeValue)||!['easy','medium','hard'].includes(difficulty)||!['black','red','random'].includes(selection))return;
   start({mode:modeValue,difficulty,selection,color:chooseLocalColor(selection,random)});
  });
  query('[data-ck-sound]').addEventListener('change',async e=>{
   sound=e.currentTarget.checked;persist();
   if(sound){try{const Audio=win.AudioContext||win.webkitAudioContext;if(!Audio)throw Error('Unavailable');audio??=new Audio();await audio.resume();tone();}catch{sound=false;persist();if(root)query('[data-ck-sound]').checked=false;}}
  });
  query('[data-ck-restart]').addEventListener('click',()=>{if(confirmReset('Restart this game? Current progress will be lost.'))start({...config});});
  query('[data-ck-new]').addEventListener('click',()=>{if(!confirmReset('Start a new game? Current progress will be lost.'))return;cancel();board?.dispose();board=null;game=null;persist();paint();});
  query('[data-ck-local-resign]').addEventListener('click',()=>{if(!game||game.state.phase!=='active')return;const color=config.mode==='local'?game.state.turn:config.color;if(win.confirm(color+' resigns? This ends the game.')){cancel();game=localResign(game,color);persist();paint();}});
  query('[data-ck-local-draw]').addEventListener('click',()=>{if(config.mode==='local'&&game?.state.phase==='active'&&game.state.continuation===null&&win.confirm('Do both players agree to a draw?')){cancel();game=localAgreeDraw(game);persist();paint();}});
  query('[data-ck-rematch]').addEventListener('click',()=>{if(game?.state.phase==='finished')start(rematchConfig(config,query('[data-ck-reverse]').checked));});
  root.addEventListener('pointerdown',()=>{if(sound){try{const Audio=win.AudioContext||win.webkitAudioContext;if(Audio){audio??=new Audio();void audio.resume().catch(()=>{});}}catch{}}},{once:true});
  paint();return true;
 }
 return {bind,unbind:unmount,destroy(){destroyed=true;unmount();void audio?.close().catch(()=>{});}};
}
