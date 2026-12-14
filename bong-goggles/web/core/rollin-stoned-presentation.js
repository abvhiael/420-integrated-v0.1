import {CATEGORIES,columnTotal} from './rollin-stoned-engine.js';
import {RS_EFFECTS,rsArtUrl} from './rollin-stoned-art.js';
export const RS_CELEBRATIONS=Object.freeze({'three-kind':['Three of a Kind',800],'four-kind':['Four of a Kind',1000],'full-house':['Full House',1200],'small-straight':['Small Straight',1000],'large-straight':['Large Straight',1500],upper:['Upper Section Bonus',1500],'rollin-stoned':['Rollin’ Stoned!',2500],victory:['Match Victory',3000]});
export const RS_TIMING=Object.freeze({begin:750,roll:1500,review:750,hold:500,score:500,next:1500});
export function scoreCelebrations(before,after){
 if(!before||!after||after.revision!==before.revision+1||before.phase!=='active'||!before.rolls)return [];
 const seat=before.turn,events=[];
 for(let j=0;j<before.cards[seat].length;j++){
  const a=before.cards[seat][j],b=after.cards[seat][j];
  for(let i=0;i<13;i++)if(a.cells[i]===null&&b.cells[i]!==null){
   const category=CATEGORIES[i],repeat=b.repeats>a.repeats;
   if(repeat||category==='rollin-stoned'&&b.cells[i]===50)events.push({kind:'rollin-stoned',points:repeat?100:50,dice:before.dice});
   else if(b.cells[i]>0&&Object.hasOwn(RS_CELEBRATIONS,category))events.push({kind:category,points:b.cells[i],dice:before.dice});
   if(!columnTotal(a).upperBonus&&columnTotal(b).upperBonus)events.push({kind:'upper',points:35,dice:before.dice});
   if(after.phase==='finished'&&after.outcome?.winners.length)events.push({kind:'victory',points:null,winners:after.outcome.winners});
   return events;
  }
 }return [];
}
export function presentation(root,win){
 const key='rs.audio.v1';let prefs={enabled:false,volume:.5},audio=null,until=0,event=null,queue=[],timer=null,revision=-1;
 try{const p=JSON.parse(win.localStorage.getItem(key));if(typeof p?.enabled==='boolean'&&Number.isFinite(p.volume)&&p.volume>=0&&p.volume<=1)prefs=p;}catch{}
 function save(){try{win.localStorage.setItem(key,JSON.stringify(prefs));}catch{}}
 function unlock(){if(!prefs.enabled)return;try{const C=win.AudioContext||win.webkitAudioContext;if(C){audio??=new C();if(audio.state==='suspended')void audio.resume().catch(()=>{});}}catch{}}
 // Original procedural audio: decaying noise for felt/wood, tuned envelopes for cues.
 function sound(kind){if(!prefs.enabled||!audio||audio.state!=='running'||root.ownerDocument.hidden||prefs.volume===0)return;
  const now=audio.currentTime,noise=['roll','land','hold','release'].includes(kind),duration=kind==='roll'?.45:noise?.10:kind==='victory'?.65:.28;
  const gain=audio.createGain();gain.gain.setValueAtTime(Math.max(.0001,prefs.volume*.16),now);gain.gain.exponentialRampToValueAtTime(.0001,now+duration);gain.connect(audio.destination);
  if(noise){const buf=audio.createBuffer(1,Math.ceil(audio.sampleRate*duration),audio.sampleRate),d=buf.getChannelData(0);for(let i=0;i<d.length;i++)d[i]=(Math.random()*2-1)*(1-i/d.length);const src=audio.createBufferSource(),f=audio.createBiquadFilter();f.type='lowpass';f.frequency.value=kind==='land'?400:kind==='roll'?1700:kind==='release'?900:1200;src.buffer=buf;src.connect(f);f.connect(gain);src.start(now);}
  else for(const [i,hz] of (kind==='victory'?[392,494,587,784]:kind==='rollin-stoned'?[330,440,660]:[440,554]).entries()){const o=audio.createOscillator();o.type='sine';o.frequency.value=hz;o.connect(gain);o.start(now+i*.055);o.stop(now+duration);}
 }
 function markup(){if(!event||win.performance.now()>=until)return '';const [name]=RS_CELEBRATIONS[event.kind],art=RS_EFFECTS[{'three-kind':'three-of-a-kind','four-kind':'four-of-a-kind'}[event.kind]||event.kind];return '<div class="rs-celebration rs-celebrate-'+event.kind+'" role="status" data-rs-celebration="'+event.kind+'">'+(art?'<img alt="" src="'+rsArtUrl(art)+'">':'')+'<strong>'+name+'</strong>'+(event.points!==null?' <span>+'+event.points+'</span>':'')+(event.winners?' · '+event.winners.map(i=>'Player '+(i+1)).join(', '):'')+(event.dice?'<span class="rs-celebration-dice">'+event.dice.join(' · ')+'</span>':'')+(['rollin-stoned','victory'].includes(event.kind)?'<span aria-hidden="true" class="rs-particles">✦ 🍃 ✦ ✦ 🍃 ✦</span>':'')+(event.kind==='victory'?'<img alt="" src="'+rsArtUrl('decor/laurel-game.png')+'">':'')+'</div>';}
 function draw(){const tray=root.querySelector('.rs-live-tray');if(!tray)return;root.querySelector('.rs-celebration')?.remove();tray.dataset.celebration=event?.kind||'';if(event)tray.insertAdjacentHTML('afterend',markup());}
 function advance(){win.clearTimeout(timer);event=queue.shift()||null;if(event){const ms=RS_CELEBRATIONS[event.kind][1];until=win.performance.now()+ms;sound(event.kind);timer=win.setTimeout(advance,ms);}draw();}
 function clear(){win.clearTimeout(timer);queue=[];event=null;until=0;draw();}
 return {controls:()=>'<label class="rs-sound"><input type="checkbox" data-rs-sound '+(prefs.enabled?'checked':'')+'> Sound</label><label class="rs-sound">Volume <input aria-label="Sound volume" type="range" min="0" max="100" value="'+Math.round(prefs.volume*100)+'" data-rs-volume></label>',change(e){if(e.target.matches('[data-rs-sound]')){prefs.enabled=e.target.checked;save();unlock();}else if(e.target.matches('[data-rs-volume]')){prefs.volume=Number(e.target.value)/100;save();unlock();}},unlock,sound,draw,reset(){clear();revision=-1;},observe(a,b){if(b.revision<=revision)return 0;revision=b.revision;if(root.ownerDocument.hidden||!a||b.revision!==a.revision+1){clear();return 0;}const events=scoreCelebrations(a,b);if(events.length){queue.push(...events);if(!event)advance();return events.reduce((n,x)=>n+RS_CELEBRATIONS[x.kind][1],0);}if(b.rolls>a.rolls){sound('land');}else if(b.held.some((v,i)=>v!==a.held[i]))sound(b.held.some((v,i)=>v&&!a.held[i])?'hold':'release');else if(a.rolls&&!b.rolls)sound('score');return 0;},clear,dispose(){clear();if(audio)void audio.close().catch(()=>{});}};
}
