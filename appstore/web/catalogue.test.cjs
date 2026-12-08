const { readFileSync } = require('node:fs');
const { test } = require('node:test');
const assert = require('node:assert/strict');
const vm = require('node:vm');

const script = readFileSync(require.resolve('./static/app.js'), 'utf8');
const [pay, token] = require('../curation/genesis-apps.json');
pay.registryServiceId = '0x' + 'a'.repeat(64);

async function render(hash, { registryAvailable = true, app = pay, detail } = {}) {
  const route = { innerHTML: '' };
  const requests = [];
  await vm.runInNewContext(script, {
    URLSearchParams, URL,
    location: { hash },
    document: { getElementById: id => id === 'route-content' ? route : { addEventListener() {} } },
    window: { addEventListener() {} },
    fetch: async path => {
      requests.push(path);
      const curated = path.startsWith('/v1/apps/curated');
      if (path.startsWith('/v1/app-history/')) {
        return { ok: true, json: async () => ({ items: [{ record: { version: 1, implementation:'0x1234' }, state:'superseded' }] }) };
      }
      if (detail) return { ok: true, json: async () => ({ application: detail }) };
      const items = curated ? [app] : [{ serviceId: app.registryServiceId || app.serviceId, active: true, version: 1 }];
      return { ok: curated || registryAvailable, status: 503, json: async () => ({ items }) };
    },
  });
  return { html: route.innerHTML, requests };
}

test('Pay appears once and is discoverable from search and categories', async () => {
  for (const [hash, path] of [
    ['#/browse', '/v1/apps/curated'],
    ['#/search/checkout', '/v1/apps/curated?q=checkout'],
    ['#/category/payments', '/v1/apps/curated?category=payments'],
  ]) {
    const { html, requests } = await render(hash);
    assert.ok(requests.includes(path));
    assert.equal((html.match(/<h2>420 Pay<\/h2>/g) || []).length, 1);
    assert.match(html, /#\/curated\/420%2Fservice%2Fpay%2Fv1/);
    assert.doesNotMatch(html, /version 1/);
  }
});

test('curated Pay remains visible during Registry outage and exposes only navigation', async () => {
  const { html: browse } = await render('#/browse', { registryAvailable: false });
  assert.match(browse, /Registry-backed listings are unavailable/);
  assert.match(browse, /420 Pay/);
  const { html } = await render('#/curated/' + encodeURIComponent(pay.serviceId), { registryAvailable: false });
  assert.match(html, /apps\/pay\/user-guide\//);
  assert.match(html, /Check Registry-backed details/);
  for (const expression of pay.expressions) assert.ok(html.includes(expression.name));
  assert.equal((html.match(/>Planned</g) || []).length, 7);
  assert.doesNotMatch(html, /pay\.420integrated\.org|Open in 420Wallet|Direct app/);
});

test('Token is discoverable without duplicating a Registry listing or enabling launch',async()=>{
 for(const [hash,path] of [['#/browse','/v1/apps/curated'],['#/search/token','/v1/apps/curated?q=token'],['#/category/finance','/v1/apps/curated?category=finance']]){
  const {html,requests}=await render(hash,{app:token});assert.ok(requests.includes(path));assert.equal((html.match(/<h2>420 Token<\/h2>/g)||[]).length,1);
 }
 const {html}=await render('#/curated/'+encodeURIComponent(token.serviceId),{app:token,registryAvailable:false});
 assert.match(html,/apps\/token\/user-guide\//);assert.match(html,/Check Registry-backed details/);
 for(const e of token.expressions)assert.ok(html.includes(e.name));
 assert.doesNotMatch(html,/Open in 420Wallet|Direct app|Production ready/);
});

test('registered and historical browser routes stay separate', async () => {
  const { html: registered } = await render('#/registered');
  assert.match(registered, /Active registered apps/);
  assert.doesNotMatch(registered, /Curated Genesis apps/);
  const { html: history } = await render('#/history/' + pay.registryServiceId);
  assert.match(history, /Historical versions/);
  assert.match(history, /Version 1 · superseded/);
  assert.doesNotMatch(history, /Open in 420Wallet|Direct app/);
});

test('application detail renders only the supported Wallet receiver for an active release', async () => {
  const launch = 'https://wallet.example.org/appstore-launch.html#version=1';
  const detail = { state:'active', listing:{canonical:{serviceId:pay.registryServiceId,version:1,active:true}}, wallet:{uri:launch},
    links:{direct:'https://curation.example.org/unapproved'} };
  const { html: active } = await render('#/app/' + pay.registryServiceId, { detail });
  assert.match(active, /href="https:\/\/wallet.example.org\/appstore-launch.html#version=1"/);
  assert.doesNotMatch(active, /curation.example.org/);
  for (const bad of [{...detail,state:'superseded'}, {...detail,wallet:{uri:'420wallet://open'}}, {...detail,wallet:{}}]) {
    const { html } = await render('#/app/' + pay.registryServiceId, { detail:bad });
    assert.match(html, /Wallet handoff unavailable/);
    assert.doesNotMatch(html, /href="[^"]*appstore-launch\.html|href="420wallet:/);
  }
});
