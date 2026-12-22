import {readFileSync} from 'node:fs';
import {expect} from '@playwright/test';
export function fixture(){return JSON.parse(readFileSync(process.env.RM12_FIXTURE,'utf8'));}
export async function connect(page,role){
 const f=fixture();await page.goto('/private/');
 await page.getByLabel('Authorized session credential').fill(f.tokens[role]);
 await page.getByLabel('Matching CSRF context').fill(f.csrf);
 await page.getByRole('button',{name:'Connect session'}).click();
 await expect(page.getByRole('heading',{name:'Authorized workspace'})).toBeVisible();
 await expect(page.locator('#session-status')).toContainText('Authenticated private session');
 await expect(page.locator('#token')).toHaveValue('');await expect(page.locator('#csrf')).toHaveValue('');
}
export async function disconnect(page){
 await page.getByRole('button',{name:'Disconnect workspace'}).click();
 await expect(page.locator('#workspace')).toBeHidden();
 await expect(page.locator('#records')).toHaveText('');
}
export async function call(request,role,path,body,extra={}){
 const f=fixture();return request.post(path,{data:body,headers:{Authorization:'Bearer '+f.tokens[role],'X-CSRF-Token':f.csrf,Origin:'https://localhost:8769',...extra}});
}
export async function control(request,action){const f=fixture();const r=await request.post('/__rm12_control',{data:{action},headers:{'X-RM12-Control':f.control}});expect(r.status()).toBe(204);}
