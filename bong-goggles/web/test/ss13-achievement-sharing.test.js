import test from 'node:test';
import assert from 'node:assert/strict';
import {showCheckersHistory} from '../core/checkers-history.js';
const shareId='12345678-1234-4123-8123-123456789abc';
const userId='23456789-1234-4234-8234-123456789abc';
class Element {
 constructor(tag){this.tag=tag;this.children=[];this._text='';this.isConnected=true;this.disabled=false;this.handlers={};}
 set textContent(x){this._text=String(x);this.children=[];}
 get textContent(){return this._text+this.children.map(x=>x.textContent).join('');}
 append(...nodes){this.children.push(...nodes);}
 replaceChildren(...nodes){this.children=nodes;this._text='';}
 addEventListener(event,fn){this.handlers[event]=fn;}
 querySelectorAll(tag){return this.children.flatMap(x=>[...(x.tag===tag?[x]:[]),...x.querySelectorAll(tag)]);}
}
test('verified account achievement consent creates, copies and revokes an opaque source ID',async()=>{
 const doc={createElement:tag=>new Element(tag)};
 const panel=new Element('section');let issued=false,clipboard='';const commands=[];
 const win={localStorage:{getItem:()=>null},navigator:{clipboard:{writeText:async value=>{clipboard=value;}}}};
 const c={principal:async()=>({subject:userId}),client:{enabled:true,request:async(path,opts={})=>{
  if(path==='/v1/classic-sessions/history-checkers')return {status:200,data:{onChain:false,wager:false,rewards:false,history:{matches:[],invitations:[],achievements:['first-crown','forged-device-badge'],stats:{completed:0,sampleSize:0,wins:0,losses:0,draws:0}}}};
  assert.equal(path,'/v1/ecosystem-shares');
  if(opts.method==='POST'){
   commands.push(opts.body);
   if(opts.body.Action==='create'){assert.equal(opts.body.Achievement,'first-crown');issued=true;return {status:201,data:{id:shareId}};}
   assert.deepEqual(opts.body,{Action:'revoke',ID:shareId});issued=false;return {status:200,data:{revoked:true}};
  }
  return {status:200,data:{shares:issued?[{ID:shareId,Achievement:'first-crown',ExpiresAt:'2027-01-01T00:00:00Z'}]:[]}};
 }}};
 await showCheckersHistory(panel,c,doc,win);
 const buttons=label=>panel.querySelectorAll('button').filter(x=>x.textContent===label);
 assert.equal(buttons('Create public share ID').length,1);
 await buttons('Create public share ID')[0].handlers.click();
 assert.match(panel.textContent,new RegExp(shareId));
 await buttons('Copy share ID')[0].handlers.click();assert.equal(clipboard,shareId);
 await buttons('Revoke share')[0].handlers.click();
 assert.equal(buttons('Revoke share').length,0);assert.equal(commands.length,2);
});
