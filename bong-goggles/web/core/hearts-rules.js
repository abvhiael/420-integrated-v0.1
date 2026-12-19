// Shared player-facing HR-3 rules. Independent of match state and polling.
const rules=[
 ['Objective','Four players receive 13 cards each from a standard 52-card deck. Avoid penalty cards; the lowest cumulative score wins.'],
 ['Passing','Select three cards to pass simultaneously: left in round one, right in round two, across in round three, and no pass in round four. Repeat this cycle.'],
 ['Playing tricks','The two of clubs opens the first trick. Play clockwise, following the suit led whenever possible. If you cannot follow suit, discard another suit. The highest card of the led suit wins the trick and leads the next; aces are high and there is no trump.'],
 ['First trick and breaking hearts','Do not discard hearts or the queen of spades on the first trick unless you have no safe discard. You may not lead hearts until a heart has been played, unless your hand contains only hearts. The queen of spades does not break hearts.'],
 ['Scoring','Each heart captured costs one point; the queen of spades costs 13 points. All other cards are worth zero. After 13 tricks, add the round penalties to each player’s total.'],
 ['Shooting the moon','Capture all 13 hearts and the queen of spades in one round to score zero yourself while each opponent receives 26 points.'],
 ['Winning','When any player reaches or exceeds the target at the end of a round, the lowest cumulative score wins. Tied lowest scores remain ties. Online target: 100; local targets: 50, 100 or 150.']
];
export function heartsRulesButton(doc){
 const trigger=doc.createElement('button');trigger.type='button';trigger.className='hr-button';trigger.textContent='Rules';trigger.setAttribute('aria-haspopup','dialog');
 trigger.addEventListener('click',()=>{
  const existing=doc.querySelector('dialog[data-hr-rules]');if(existing?.open)return;existing?.remove();
  const dialog=doc.createElement('dialog');dialog.dataset.hrRules='';dialog.setAttribute('aria-label','Hearts rules');dialog.style.cssText='max-width:min(680px,90vw);max-height:85vh;overflow:auto;padding:24px;background:#152b20;color:white;border:1px solid #80977b;border-radius:12px';
  const title=doc.createElement('h1');title.textContent='Hearts — Rules';dialog.append(title);
  for(const [heading,copy] of rules){const h=doc.createElement('h2'),p=doc.createElement('p');h.textContent=heading;p.textContent=copy;dialog.append(h,p);}
  const print=doc.createElement('button');print.type='button';print.className='hr-button';print.textContent='Print Rules';
  print.addEventListener('click',()=>{const w=doc.defaultView.open('','_blank');if(!w){print.textContent='Allow pop-ups to print rules';return;}const d=w.document;d.title='BongGoggles — Hearts rules';const main=d.createElement('main');main.append(d.importNode(title,true));for(const node of dialog.querySelectorAll('h2,p'))main.append(d.importNode(node,true));d.body.replaceChildren(main);w.focus();w.print();});
  const close=doc.createElement('button');close.type='button';close.className='hr-button';close.textContent='Close';close.addEventListener('click',()=>dialog.close());dialog.append(print,close);
  dialog.addEventListener('close',()=>{dialog.remove();const next=trigger.isConnected?trigger:doc.querySelector('button[data-hr-rules-trigger]');next?.focus();},{once:true});doc.body.append(dialog);dialog.showModal();close.focus();
 });trigger.dataset.hrRulesTrigger='';return trigger;
}
