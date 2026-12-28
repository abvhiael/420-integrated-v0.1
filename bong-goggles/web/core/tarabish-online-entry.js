import {mountTarabishOnline} from './tarabish-online.js';
const app=mountTarabishOnline(document.querySelector('#tb-online'));
window.addEventListener('pagehide',()=>app.dispose(),{once:true});
