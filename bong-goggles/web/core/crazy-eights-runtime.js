import {createCrazyEightsLocal} from './crazy-eights-local.js';
import {mountCrazyEightsTable} from './crazy-eights-ui.js';
const path='/games/crazy-eights/play';
let host=null,session=null,table=null,timer=null,epoch=0,cleanup=null;
function clear(){
 epoch++;clearTimeout(timer);timer=null;cleanup?.();cleanup=null;table?.dispose();table=null;session=null;host=null;
}
export function preserveCrazyEights(root,win=window){
 return win.location.pathname===path&&host?.isConnected&&root.contains(host);
}
export function bindCrazyEights(root,win=window){
 if(win.location.pathname!==path){clear();return;}
 const node=root.querySelector('[data-ce-local]');
 if(!node||node===host)return;
 clear();host=node;const doc=node.ownerDocument,generation=epoch;
 const form=doc.createElement('form');form.className='ce-setup';
 form.innerHTML='<h1>Crazy Eights</h1><p>Wallet-free local practice or pass-and-play. No account, wagers or rewards. Keep the device with the current player.</p><label>Players <select name="players"><option>2</option><option>3</option><option>4</option></select></label><label>Opponents <select name="mode"><option value="human">Local pass-and-play</option><option value="easy">Computer — Easy</option><option value="medium">Computer — Medium</option><option value="hard">Computer — Hard</option></select></label><button type="submit">Start local match</button>';
 node.replaceChildren(form);
 function schedule(){
  clearTimeout(timer);
  if(generation!==epoch||!session?.botPending())return;
  timer=setTimeout(()=>{
   if(generation!==epoch||!host?.isConnected||!session?.botPending())return;
   table.update(session.bot());schedule();
  },180);
 }
 form.addEventListener('submit',e=>{
  e.preventDefault();if(session||generation!==epoch)return;
  const data=new FormData(form);
  session=createCrazyEightsLocal({players:Number(data.get('players')),mode:data.get('mode')});
  table=mountCrazyEightsTable(node,{view:session.view(),submit:action=>{
   if(generation!==epoch)throw Error('Match closed');
   const view=session.human(action);schedule();return view;
  }});
  schedule();
 });
 const conceal=()=>{if(doc.hidden&&session&&table)table.update(session.conceal());};
 doc.addEventListener('visibilitychange',conceal);
 cleanup=()=>doc.removeEventListener('visibilitychange',conceal);
}
