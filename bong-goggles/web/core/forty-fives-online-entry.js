import {mountFortyFivesOnline} from './forty-fives-online.js';
// Source entry is fail-closed. Restricted build replaces this module only.
const app=mountFortyFivesOnline(document.querySelector('#ff-online'),{enabled:false});
window.addEventListener('pagehide',()=>app.dispose(),{once:true});
