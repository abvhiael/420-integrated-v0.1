// Personal achievements only. Device achievements are never submitted to the server.
export const ACHIEVEMENTS=Object.freeze({
 'first-crown':['First Crown','Promote your first checker'],
 'double-trouble':['Double Trouble','Capture two pieces in one turn'],
 'triple-threat':['Triple Threat','Capture three pieces in one turn'],
 'royal-court':['Royal Court','Have four kings simultaneously'],
 'clean-sweep':['Clean Sweep','Win by capturing all opposing pieces'],
 'against-odds':['Against the Odds','Win after a material disadvantage'],
 'wrong-game':['Checkmate? Wrong Game!','Win by leaving the opponent without legal moves'],
 'champion':['BongGoggles Champion','Defeat the Hard computer opponent']
});
const key='bg.checkers.achievements.v1';
export const achievementIDs=ids=>Array.isArray(ids)?[...new Set(ids.filter(x=>Object.hasOwn(ACHIEVEMENTS,x)))]:[];
const count=(s,c)=>s.board.filter(p=>p.toLowerCase()===c).length;
const material=(s,c)=>s.board.reduce((n,p)=>n+(p.toLowerCase()===c?(p===p.toUpperCase()?2:1):0),0);
export function advanceAchievements(progress,before,after,move,reason,color,hard=false){
 const c=color==='black'?'b':'r',other=c==='b'?'r':'b';
 const ids=new Set(achievementIDs(progress.ids)), own=before.turn===color;
 let captures=own?progress.captures||0:0,behind=!!progress.behind||material(before,c)<material(before,other)||material(after,c)<material(after,other);
 if(own&&move&&Number.isInteger(move.from)&&Number.isInteger(move.to)){
  if(before.board[move.from]===c&&after.board[move.to]===c.toUpperCase())ids.add('first-crown');
  if(count(after,other)<count(before,other)){captures+=count(before,other)-count(after,other);if(captures>=2)ids.add('double-trouble');if(captures>=3)ids.add('triple-threat');}
 }
 if(after.board.filter(p=>p===c.toUpperCase()).length>=4)ids.add('royal-court');
 if(after.phase==='finished'&&after.winner===color){
  if(reason==='no-legal-moves'){ids.add('wrong-game');if(count(after,other)===0)ids.add('clean-sweep');}
  if(behind)ids.add('against-odds');
  if(hard&&reason==='no-legal-moves')ids.add('champion');
 }
 return {ids:[...ids],captures:after.turn===color&&after.continuation!==null?captures:0,behind};
}
export function loadDeviceAchievements(win){try{return achievementIDs(JSON.parse(win.localStorage.getItem(key)||'[]'));}catch{return [];}}
export function saveDeviceAchievements(win,ids){try{win.localStorage.setItem(key,JSON.stringify(achievementIDs([...loadDeviceAchievements(win),...ids])));}catch{}}
export function renderAchievements(parent,doc,ids,label){
 const section=doc.createElement('section'),h=doc.createElement('h4');h.textContent=label;section.append(h);
 const set=new Set(achievementIDs(ids)),list=doc.createElement('ul');
 for(const [id,[name,description]] of Object.entries(ACHIEVEMENTS)){const li=doc.createElement('li');li.textContent=(set.has(id)?'Unlocked: ':'Locked: ')+name+' — '+description;list.append(li);}
 section.append(list);parent.append(section);
}
