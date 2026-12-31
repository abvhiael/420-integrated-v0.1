import {mountFortyFivesOnline} from './forty-fives-online.js';
// Source entry is fail-closed. Restricted build replaces this module only.
const options={enabled:false};
if(options.enabled)options.rankOrder=(await import('/games/45s/engine.mjs')).rankOrder;
const app=mountFortyFivesOnline(document.querySelector('#ff-online'),options);
window.addEventListener('pagehide',()=>app.dispose(),{once:true});
