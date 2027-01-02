import {validateHistory,roads,statistics} from './history.mjs';
import {baccaratCardPath} from './art.js';
const el=(tag,text)=>{const x=document.createElement(tag);if(text!==undefined)x.textContent=text;return x;};
const fmt=n=>(n/100).toLocaleString('en-CA',{minimumFractionDigits:2,maximumFractionDigits:2});
const label={PLAYER:'Player',BANKER:'Banker',TIE:'Tie',RED:'Red',BLUE:'Blue'};
const layouts=[['bead','Bead Plate'],['big','Big Road'],['eye','Big Eye Boy'],['small','Small Road'],['cockroach','Cockroach Pig']];
const symbols={bead:{PLAYER:'P',BANKER:'B',TIE:'T'},big:{PLAYER:'○',BANKER:'○',TIE:'╱'},eye:{RED:'○',BLUE:'○'},small:{RED:'●',BLUE:'●'},cockroach:{RED:'╱',BLUE:'╱'}};
function drawRoad(key,name,marks){
 const section=el('section');section.append(el('h3',name));
 const scroll=el('div');scroll.className='bac-road-scroll';scroll.tabIndex=0;scroll.setAttribute('aria-label',name+' historical grid');
 const grid=el('div');grid.className='bac-road-grid';grid.setAttribute('role','img');grid.setAttribute('aria-label',name+': '+(marks.length?marks.map(x=>label[x.kind]+(x.ties?' with '+x.ties+' ties':'')).join(', '):'No marks yet'));
 const width=marks.reduce((w,m)=>Math.max(w,m.col+1),12),cells=new Map(marks.map(x=>[x.col+':'+x.row,x]));grid.style.gridTemplateColumns='repeat('+width+',27px)';
 for(let row=0;row<6;row++)for(let col=0;col<width;col++){const mark=cells.get(col+':'+row),cell=el('span',mark?symbols[key][mark.kind]:'');cell.className='bac-road-cell';cell.setAttribute('aria-hidden','true');if(mark){cell.dataset.kind=mark.kind;cell.title=label[mark.kind]+' · historical entry '+mark.round+(mark.ties?' · '+mark.ties+' ties':'');if(mark.ties){const tie=el('small','╱'+mark.ties);tie.className='tie';cell.append(tie);}}grid.append(cell);}
 scroll.append(grid);section.append(scroll);return section;
}
function statGrid(stats){
 const dl=el('dl');dl.className='bac-stat-grid';const pairs=[['Settled rounds',stats.rounds],['Player',stats.PLAYER],['Banker',stats.BANKER],['Tie',stats.TIE],['Natural rounds',stats.naturalRounds],['Player natural 8',stats.playerNatural8],['Player natural 9',stats.playerNatural9],['Banker natural 8',stats.bankerNatural8],['Banker natural 9',stats.bankerNatural9]];
 if(stats.ownRounds)pairs.push(['Your rounds',stats.ownRounds],['Selections',stats.selected],['Wins',stats.wins],['Losses',stats.losses],['Pushes',stats.pushes],['Abstentions',stats.abstentions],['Selected chips',fmt(stats.stakeMinor)],['Net chips (excludes free resets)',fmt(stats.netMinor)]);
 for(const [k,v] of pairs){const div=el('div');div.append(el('dt',k),el('dd',String(v)));dl.append(div);}return dl;
}
function replay(node,r){
 node.replaceChildren(el('h3','Round '+r.roundNo+' — '+label[r.result.outcome]+(r.result.natural?' · Natural':'')+' (historical replay)'));
 for(const [h,name] of [['player','Player'],['banker','Banker']]){
  node.append(el('p',name+' · '+r.result[h+'Total']));
  const cards=el('div');cards.className='bac-replay-cards';for(const c of r[h]){const img=el('img');const suit=({C:'clubs',D:'diamonds',H:'hearts',S:'spades'})[c.suit];img.src=baccaratCardPath(suit,c.rank.toLowerCase());img.alt=c.rank+' of '+suit;cards.append(img);}node.append(cards);
 }
 if(r.own)node.append(el('p','Your selection: '+(label[r.own.selection]||'Abstain')+' · net '+fmt(r.own.netMinor)+' · settled balance '+fmt(r.own.balanceMinor)));
}
export function mountHistory(dialog,{load}){
 let version=0,rows=[],current=0,hasMore=false;
 dialog.classList.add('bac-history');const title=el('h2','Round history and statistics');const note=el('p','Historical results only — not a prediction system. Red and blue on derived roads describe past patterns, not Player or Banker selections.');
 const status=el('p');status.setAttribute('role','status');const tools=el('div');tools.className='history-controls';const selector=el('select');selector.setAttribute('aria-label','History shoe');const labelNode=el('label','Roads for ');labelNode.append(selector);const more=el('button','Load more history');more.type='button';const close=el('button','Close history');close.type='button';tools.append(labelNode,more,close);
 const stats=el('div'),grids=el('div'),list=el('ol'),preview=el('section');list.className='bac-history-list';list.setAttribute('aria-label','Chronological settled rounds');
 dialog.replaceChildren(title,note,status,tools,el('h3','Session statistics (loaded history)'),stats,grids,el('h3','Settled rounds'),list,preview);
 function render(){
  const gens=[...new Set(rows.map(x=>x.generation))],selected=selector.value;selector.replaceChildren(...gens.map(g=>{const o=el('option',g?'Shoe '+g:'Legacy shoe boundary unknown');o.value=String(g);return o;}));if(gens.includes(Number(selected))&&selected!=='')selector.value=selected;else if(gens.length)selector.value=String(gens.at(-1));
  const subset=rows.filter(x=>x.generation===Number(selector.value)),boards=roads(subset.map(x=>x.result.outcome));stats.replaceChildren(statGrid(statistics(rows)));grids.replaceChildren(el('h3',Number(selector.value)===0&&gens.length?'Legacy records — shoe boundaries unknown':'Selected shoe statistics'),statGrid(statistics(subset)),...layouts.map(([key,name])=>drawRoad(key,name,boards[key])));
  list.replaceChildren(...rows.slice().reverse().map(r=>{const li=el('li'),button=el('button','Replay round '+r.roundNo);button.type='button';button.onclick=()=>replay(preview,r);li.append(el('span','Round '+r.roundNo+' · '+label[r.result.outcome]+' '+r.result.playerTotal+'–'+r.result.bankerTotal+(r.result.natural?' · Natural':'')),button);return li;}));
  status.textContent=rows.length+' settled rounds loaded'+(hasMore?' — additional history available.':'.');more.hidden=!hasMore;
 }
 async function fetchPage(reset){const v=version;if(reset){rows=[];current=0;hasMore=false;preview.replaceChildren();grids.replaceChildren();stats.replaceChildren();list.replaceChildren();}status.textContent='Loading settled history…';more.disabled=true;try{const page=await load(current);if(v!==version)return;const validated=validateHistory([...rows,...page.rows]);if(!Number.isSafeInteger(page.nextAfter)||page.nextAfter!==(validated.at(-1)?.roundNo??current)||typeof page.hasMore!=='boolean'||page.hasMore&&page.nextAfter<=current)throw Error('Invalid history cursor');rows=validated;current=page.nextAfter;hasMore=page.hasMore;render();}catch(e){if(v===version){rows=[];current=0;hasMore=false;stats.replaceChildren();grids.replaceChildren();list.replaceChildren();preview.replaceChildren();status.textContent='History unavailable — reopen to retry.';more.hidden=true;}}finally{if(v===version)more.disabled=false;}}
 selector.onchange=()=>{preview.replaceChildren();render();};more.onclick=()=>void fetchPage(false);close.onclick=()=>dialog.close();dialog.addEventListener('close',()=>{version++;rows=[];stats.replaceChildren();grids.replaceChildren();list.replaceChildren();preview.replaceChildren();status.textContent='';});
 return {open(){version++;if(!dialog.open)dialog.showModal();void fetchPage(true);},close(){version++;if(dialog.open)dialog.close();}};
}
