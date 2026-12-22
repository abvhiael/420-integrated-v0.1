// Reuse qualified public projections. Never consume URL, storage, network or caller data.
import {consumerSnapshot} from './consumer.mjs';
import {courierStatus} from './courier.mjs';
import {courierJourney} from './journey.mjs';
import {retailerStatus} from './retailer.mjs';
const consumer=consumerSnapshot();
const states=Object.freeze({
 'consumer.account':consumer.account.state,'consumer.wallet':consumer.wallet.state,'consumer.orders':consumer.orders.state,'consumer.receipts':consumer.receipts.state,
 ...Object.fromEntries(Object.entries(courierStatus()).filter(([k])=>k!=='reason').map(([k,v])=>['courier.'+k,v])),
 ...Object.fromEntries(Object.entries(courierJourney()).filter(([k])=>k!=='reason').map(([k,v])=>['journey.'+k,v])),
 ...Object.fromEntries(Object.entries(retailerStatus()).filter(([k])=>k!=='reason').map(([k,v])=>['retailer.'+k,v])),
});
for(const element of document.querySelectorAll('[data-status]')){
 const key=element.dataset.status;
 if(Object.hasOwn(states,key)){
  const state=states[key];element.dataset.state=state;
  const label=state.toLowerCase().replaceAll('_',' ');
  element.textContent=label[0].toUpperCase()+label.slice(1);
 }
}
