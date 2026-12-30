import {FF_ART,ffAsset,ffCard,applyFFArtwork} from './forty-fives-art.js';
const el=id=>document.getElementById(id);const back=el('back-choice'),table=el('table-choice'),avatar=el('avatar-choice'),frame=el('frame-choice');
function options(select,items){for(const [id,name] of items){const o=document.createElement('option');o.value=id;o.textContent=name;select.append(o)}}
options(back,FF_ART.backs.map(x=>[x.id,x.label]));options(table,FF_ART.tables.map(x=>[x.id,x.label]));options(avatar,FF_ART.avatars.map((_,i)=>[i,'Avatar '+(i+1)]));options(frame,FF_ART.frames.map((p,i)=>[i,p.split('/').at(-1).replace('.png','')]));
function update(){applyFFArtwork({stage:el('stage'),back:el('back'),avatar:el('avatar'),frame:el('frame')},{back:back.value,table:table.value,avatar:Number(avatar.value),frame:Number(frame.value)})}
for(const e of [back,table,avatar,frame])e.addEventListener('change',update);el('wallpaper').src=ffAsset(FF_ART.wallpaper);el('face').src=ffCard('spades',5);
for(const [s,ranks] of Object.entries(FF_ART.cards))for(const r of Object.keys(ranks)){const img=document.createElement('img');img.src=ffCard(s,r);img.alt=r.toUpperCase()+' of '+s;el('deck').append(img)}update();