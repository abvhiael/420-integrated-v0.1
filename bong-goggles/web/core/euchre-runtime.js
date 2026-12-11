import {createEuchreLocal} from './euchre-local.js';
import {mountEuchreTable} from './euchre-ui.js';
const path='/games/euchre/play';
let host=null,game=null,table=null,timer=null,epoch=0;
export const preserveEuchre=(root,win=window)=>win.location.pathname===path&&!win.location.search&&!!host?.isConnected&&root.contains(host);
function clear(){epoch++;clearTimeout(timer);timer=null;table?.dispose();table=null;game=null;host=null;}
export function bindEuchre(root,win=window){if(win.location.pathname!==path||win.location.search){clear();return;}const node=root.querySelector('[data-eu-local]');if(!node||node===host)return;clear();host=node;const generation=epoch;const form=node.ownerDocument.createElement('form');form.className='eu-setup';form.innerHTML='<h1>Euchre</h1><p>Four-player wallet-free partnership practice. No wagers or rewards.</p><label>Computer difficulty <select name="level"><option value="easy">Easy</option><option value="medium" selected>Medium</option><option value="hard">Hard</option></select></label><button type="submit">Start local match</button><a href="/games/euchre" data-route="classic-game">Return to Lobby</a>';node.replaceChildren(form);
 const alive=()=>generation===epoch&&host?.isConnected&&win.location.pathname===path&&!win.location.search;
 function display(v,prior){clearTimeout(timer);const trick=v.round===prior?.round&&v.completed.length>prior.completed.length;const announcement=!!v.announcement;const delay=trick||announcement?1800:1500;table.update(v,trick||announcement);timer=setTimeout(()=>{if(!alive())return;table.update(game.view());if(game.botPending()){const old=game.view();display(game.bot(),old);}},delay);if(!trick&&!announcement&&!game.botPending()){clearTimeout(timer);timer=null;}}
 form.addEventListener('submit',e=>{e.preventDefault();if(game||!alive())return;game=createEuchreLocal({level:new FormData(form).get('level')});table=mountEuchreTable(node,{view:game.view(),submit:m=>{if(!alive())throw Error('Closed');const old=game.view();display(game.human(m),old);}});display(game.view());});
}
