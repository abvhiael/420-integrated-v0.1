const { test, expect } = require('@playwright/test');
const AxeBuilder = require('@axe-core/playwright').default;

test.beforeEach(async ({ page }) => {
  page.on('pageerror', error => console.log('[RR9 PAGEERROR]', error.stack || error.message));
  page.on('console', message => { if (message.type() === 'error') console.log('[RR9 CONSOLE]', message.text()); });
  await page.route('**/v1/news/sources', route => route.fulfill({
    status: 200, contentType: 'application/json',
    body: JSON.stringify({ sources: [{id:'source-a',name:'Source A',home_url:'https://publisher.example',attribution:'Source A'}] })
  }));
  await page.route('**/v1/news/topics', route => route.fulfill({
    status: 200, contentType: 'application/json', body: JSON.stringify({ topics: ['policy'] })
  }));
  await page.route('**/v1/news?*', route => route.fulfill({
    status: 200, contentType: 'application/json',
    body: JSON.stringify({items:[{id:'news-1',source_id:'source-a',source_name:'Source A',title:'Cannabis policy update',summary:'Independent report',canonical_url:'https://publisher.example/story',attribution:'Source A'}],next_cursor:''})
  }));
  await page.route('**/v1/publications?*', route => route.fulfill({
    status:200, contentType:'application/json', body:JSON.stringify({items:[],next_cursor:''})
  }));
  await page.route('**/v1/editorial/publications**', route => route.fulfill({
    status:401,contentType:'application/json',body:JSON.stringify({error:'SESSION_REQUIRED'})
  }));
});

test.afterEach(async ({page},testInfo) => {
  if (testInfo.status !== testInfo.expectedStatus && !page.isClosed()) {
    const snapshot = await page.evaluate(() => ({
      hash:location.hash,
      readyState:document.readyState,
      sections:Array.from(document.querySelectorAll('.view')).map(node=>({id:node.id,hidden:node.hidden,display:getComputedStyle(node).display})),
      newsCards:document.querySelectorAll('#news-feed article').length,
      newsText:document.querySelector('#news-feed')?.textContent?.slice(0,400),
      topicsHeading:document.querySelector('#topics-title')?.textContent,
      appStatus:document.querySelector('#app-status')?.textContent
    })).catch(error=>({captureError:error.message}));
    console.log('[RR9 PAGESTATE]', JSON.stringify(snapshot));
  }
});

test('anonymous news is attributed and links to original without script injection', async ({page}) => {
  await page.goto('http://127.0.0.1:8765/#news');
  await expect(page.getByRole('heading', {name:'Cannabis News'})).toBeVisible();
  await expect(page.getByText('Cannabis policy update')).toBeVisible();
  const original=page.getByRole('link',{name:/Read original article at Source A/});
  await expect(original).toHaveAttribute('href','https://publisher.example/story');
  await expect(original).toHaveAttribute('rel',/noopener/);
  await expect(page.locator('#news-feed article[data-kind="external-news"] .attribution')).toBeVisible();
});

test('protected editorial route fails closed without verified wallet', async ({page}) => {
  await page.goto('http://127.0.0.1:8765/#editorial');
  await expect(page.getByText(/Not connected/)).toBeVisible();
  await page.getByRole('button',{name:'Connect Wallet'}).click();
  await expect(page.getByRole('status')).toContainText('qualified 420 Wallet authentication gateway is not available');
});

test('mobile navigation and skip link remain keyboard-accessible', async ({page}) => {
  await page.setViewportSize({width:390,height:844});
  await page.goto('http://127.0.0.1:8765/#news');
  await page.keyboard.press('Tab');
  await expect(page.getByRole('link',{name:'Skip to content'})).toBeFocused();
  await page.getByRole('link',{name:'Topics',exact:true}).click();
  await expect(page.getByRole('heading',{name:'Topics'})).toBeVisible();
});

test('anonymous news page has no serious accessibility violations', async ({page}) => {
  await page.goto('http://127.0.0.1:8765/#news');
  await expect(page.getByText('Cannabis policy update')).toBeVisible();
  const scan=await new AxeBuilder({page}).analyze();
  expect(scan.violations.filter(v=>['critical','serious'].includes(v.impact))).toEqual([]);
});

test('RR-R03 Wallet session is memory-only, scope verified and logout confirmed', async ({page}) => {
  const wallet = '0x' + 'a'.repeat(40);
  const profile = '0x' + '3'.repeat(64);
  const origin = 'http://127.0.0.1:8765';
  const token = 'T'.repeat(43);
  const nonce = 'N'.repeat(43);
  const audience = '420/service/reefer-review/v1';
  let revoked = false, signed = false, challenges = 0;
  await page.addInitScript(({wallet}) => {
    window.ethereum = {
      async request({method}) {
        if(method === 'eth_requestAccounts' || method === 'eth_accounts') return [wallet];
        if(method === 'eth_chainId') return '0x1a4';
        if(method === 'eth_getCode') return '0x';
        if(method === 'personal_sign') return '0x' + '1'.repeat(130);
        throw new Error('Unexpected wallet operation');
      },
      on() {}
    };
  }, {wallet});
  await page.route('**/v1/wallet/session/**', async route => {
    const req = route.request();
    const op = new URL(req.url()).pathname.split('/').pop();
    const respond = (body, status=200) => route.fulfill({status,contentType:'application/json',body:JSON.stringify(body)});
    if(op === 'config') return respond({origin,chain_id:420,network:'local',protocol:'reefer-wallet-session-v1'});
    if(op === 'begin') {
      const q = req.postDataJSON();
      expect(q).toEqual({wallet,profile,kind:'eoa',capability:'reefer.author',chain_id:420});
      challenges++;
      revoked=false;
      const expiry = new Date(Math.floor(Date.now()/1000)*1000+120000).toISOString();
      const message = [
        'ReeferReview application session','Origin: '+origin,'Audience: '+audience,
        'Chain ID: 420','Network: local','Wallet: '+wallet,'Identity profile: '+profile,
        'Kind: eoa','Capability: reefer.author','Nonce: '+nonce,'Expires (Unix): '+Math.floor(Date.parse(expiry)/1000),
        'Purpose: editorial application access only. No transaction, spending, contract execution or financial authority.'
      ].join('\n');
      return respond({id:nonce,message,expires_at:expiry});
    }
    if(op === 'complete') {
      expect(req.postDataJSON()).toEqual({challenge_id:nonce,signature:'0x'+'1'.repeat(130)});
      signed = true;
      return respond({token,subject:profile,wallet,capabilities:['reefer.author'],expires_at:expiry});
    }
    if(op === 'status') {
      expect(req.headers().authorization).toBe('Bearer '+token);
      return respond({Subject:profile,Wallet:wallet,Audience:audience,ChainID:420,Network:'local',
        IdentityActive:true,Revoked:revoked,Capabilities:{'reefer.author':true},ExpiresAt:expiry});
    }
    if(op === 'logout') {
      expect(req.headers().authorization).toBe('Bearer '+token);
      revoked = true;
      return respond({revoked:true});
    }
    return respond({error:'not found'},404);
  });
  const expiry = new Date(Date.now()+840000).toISOString();
  await page.route('**/v1/editorial/publications**', route => {
    expect(route.request().headers().authorization).toBe('Bearer '+token);
    return route.fulfill({status:200,contentType:'application/json',body:JSON.stringify({items:[],next_cursor:''})});
  });
  await page.goto(origin+'/#editorial');
  await page.locator('#session-profile').fill(profile);
  await page.getByRole('button',{name:'Connect Wallet'}).click();
  await expect(page.locator('#session-state')).toContainText('Connected as '+profile);
  expect(signed).toBe(true);
  expect(challenges).toBe(1);
  expect(await page.evaluate(token=>Object.values(localStorage).concat(Object.values(sessionStorage)).includes(token),token)).toBe(false);
  await page.getByRole('button',{name:'Sign out'}).click();
  await expect(page.locator('#session-state')).toContainText('Not connected');
  await expect.poll(()=>revoked).toBe(true);
  await page.getByRole('button',{name:'Connect Wallet'}).click();
  await expect(page.locator('#session-state')).toContainText('Connected as '+profile);
  expect(challenges).toBe(2);
});
