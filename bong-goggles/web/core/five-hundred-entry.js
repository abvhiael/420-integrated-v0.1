import {mountFiveHundred,localPlayAllowed} from './five-hundred-table.js';
const root=document.querySelector('#fh-app');
if(localPlayAllowed(location.hostname))mountFiveHundred(root,{mode:'single'});
else {root.replaceChildren();const p=document.createElement('p');p.className='fh-closed';p.textContent='500 — Cinq Cent · Not yet released / Pas encore disponible';root.append(p);const a=document.createElement('a');a.href='/games';a.textContent='BongGoggles Games / Jeux';root.append(a);}
