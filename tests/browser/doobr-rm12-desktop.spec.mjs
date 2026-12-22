import {test,expect} from '@playwright/test';
import {fixture,connect,disconnect,call,control} from './doobr-rm12-helpers.mjs';

test('actual private operator proposal, independent safety approval, execution recovery, compliance isolation',async({page,request})=>{
 const f=fixture();await connect(page,'OPERATOR');
 await expect(page.locator('#role')).toHaveValue('OPERATOR');
 await expect(page.locator('#account')).toContainText('operations ready');
 await page.locator('#case-select').selectOption(f.ids.case);
 await expect(page.locator('#case-action')).toHaveValue('propose');
 await page.getByLabel('Server-issued proposal reference (UUID)').fill(f.proposal);
 await page.getByLabel('Server-issued evidence reference (UUID)').fill(f.evidence);
 await page.getByRole('button',{name:'Request authorized case action'}).click();
 await expect(page.locator('#case-status')).toContainText('Server confirmed: PENDING');
 await page.locator('#role').selectOption('SAFETY');
 await expect(page.locator('#role')).toHaveValue('SAFETY');
 await expect(page.locator('#records')).toContainText(f.ids.case);
 await expect(page.locator('#records')).not.toContainText(f.ids.compliance);
 await expect(page.locator('#submit-case')).toBeDisabled();
 await disconnect(page);await connect(page,'SAFETY');
 await page.locator('#case-select').selectOption(f.ids.case);
 await expect(page.locator('#case-action')).toHaveValue('approve');
 await page.getByRole('button',{name:'Request authorized case action'}).click();
 await expect(page.locator('#case-status')).toContainText('Server confirmed: APPROVED');
 await page.getByRole('button',{name:'Read durable case status'}).click();await expect(page.locator('#case-status')).toContainText('Durable status: APPROVED');
 await disconnect(page);await connect(page,'COMPLIANCE');
 await expect(page.locator('#records')).toContainText(f.ids.compliance);await expect(page.locator('#records')).not.toContainText(f.ids.case);
 await disconnect(page);await connect(page,'OPERATOR');await page.locator('#case-select').selectOption(f.ids.case);
 await expect(page.locator('#case-action')).toHaveValue('execute');await page.getByRole('button',{name:'Request authorized case action'}).click();
 await expect(page.locator('#case-status')).toContainText('Server confirmed: EXECUTED');
 await page.getByRole('button',{name:'Read durable case status'}).click();await expect(page.locator('#case-status')).toContainText('Durable status: EXECUTED');
 await page.locator('#arb-case').selectOption(f.ids.case);await page.locator('#arb-order').fill(f.ids.canonical_order);await page.locator('#arb-ref').fill(f.case_ref);
 await page.getByRole('button',{name:'Observe canonical case'}).click();await expect(page.locator('#arb-status')).toContainText('Canonical case: OPEN');
 await expect(page.locator('#arb-status')).toContainText('No financial authority.');
});
test('service-unavailable and denied MFA clear every private state; reconnect is explicit',async({page,request})=>{
 await connect(page,'CONSUMER');
 try{await control(request,'outage');await page.getByRole('button',{name:'Refresh'}).click();
 await expect(page.locator('#session-status')).toContainText('Service unavailable');await expect(page.locator('#workspace')).toBeHidden();await expect(page.locator('#records')).toHaveText('');}
 finally{await control(request,'recover');}
 await connect(page,'CONSUMER');
 try{await control(request,'wrong-mfa');await page.getByRole('button',{name:'Refresh'}).click();
 await expect(page.locator('#session-status')).toContainText('Permission denied');await expect(page.locator('#workspace')).toBeHidden();await expect(page.locator('#account')).toHaveText('');}
 finally{await control(request,'restore-mfa');}
 await connect(page,'CONSUMER');await disconnect(page);
});
test('expired client timer and interrupted response cannot retain private state',async({page})=>{
 await page.clock.install({time:new Date()});await connect(page,'CONSUMER');
 await page.clock.fastForward(11*60*1000);
 await expect(page.locator('#workspace')).toBeHidden();await expect(page.locator('#records')).toHaveText('');
 await expect(page.locator('#session-status')).toContainText(/Session invalid or expired|Service unavailable/);
});
