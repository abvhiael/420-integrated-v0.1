import {decideSpadesAI} from './spades-ai.js';
self.onmessage=e=>{const {id,input,level}=e.data;try{self.postMessage({id,result:decideSpadesAI(input,level)});}catch(error){self.postMessage({id,error:String(error.message??error)});}};
