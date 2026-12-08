import assert from 'node:assert/strict';
import { chromium } from '../../appstore/qualification/browser/node_modules/playwright/index.mjs';
const [base, alice, bob] = process.argv.slice(2);
const browser = await chromium.launch({headless:true,executablePath:process.env.APPSTORE_CHROMIUM_PATH});
try {
  const open=async token=>{
    const page=await browser.newPage();
    page.setDefaultTimeout(5000);
    page.on('pageerror',error=>console.error(error.message));
    page.on('requestfailed',request=>console.error(request.url(),request.failure()?.errorText));
    await page.goto(base);
    await page.getByLabel('Private inbox access token').fill(token);
    await page.getByRole('button',{name:'Open private inbox'}).click();
    await page.locator('#session-form').waitFor({state:'hidden'});
    return page;
  };
  const first=await open(alice);
  const second=await open(bob);
  await first.getByRole('heading',{name:'420Notifications release registered'}).waitFor();
  await second.getByText('no notifications match these filters').waitFor();
  const wallet=first.getByRole('link',{name:'open in 420Wallet'});
  assert.match(await wallet.getAttribute('href'),/^https:\/\/wallet\.example\.org\/appstore-launch\.html#/);
  assert.equal(await second.getByRole('link',{name:'open in 420Wallet'}).count(),0);
  assert.equal(first.url(),base+'/');
  console.log('PASS: Chromium private inbox and independent owner sessions');
} finally {
  await browser.close();
}
