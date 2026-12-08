import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { chromium } from 'playwright';
import { keccak256Hex } from '../../../wallet/web/core/keccak.js';

const appstore = 'https://appstore.example.org';
const wallet = 'https://wallet.example.org';
const destination = 'https://application.example.org/';
const rpc = 'https://rpc.example.org/';
const serviceId = '0x' + 'a'.repeat(64);
const digest = byte => '0x' + byte.repeat(64);
const word = value => BigInt(value).toString(16).padStart(64, '0');
const registry = '0x0000000000000000000000000000000000000434';
const genesis = digest('b');
const finalized = digest('c');
const latest = digest('d');
const runtime = '0x6000';
const codeHash = keccak256Hex(Uint8Array.of(0x60, 0x00));
const launch = wallet + '/appstore-launch.html#' + new URLSearchParams({
  chainId: '420', serviceId, version: '2', destination, checkpoint: '12', blockHash: finalized,
});
const config = { network: { chainId: 420, rpcUrl: rpc }, appstoreLaunch: {
  schema: '420-appstore-launch-v1', chainId: 420, genesisHash: genesis, registryAddress: registry,
  registryRuntimeHash: codeHash, releases: [{ serviceId, version: 2, origin: new URL(destination).origin, url: destination }],
} };
const canonical = { serviceId, version: 2, active: true, implementation: registry };
const application = { state: 'active', listing: { canonical }, wallet: { uri: launch } };
const assets = new Map([
  [appstore + '/', '../../web/static/index.html'],
  [appstore + '/app.js', '../../web/static/app.js'],
  ...['appstore-launch.html', 'appstore-launch.js', 'core/appstore-launch.js', 'core/keccak.js',
      'core/genesis-wallet-integration420.js', 'core/genesis-app-catalog.js'].map(
    file => [wallet + '/' + file, '../../../wallet/web/' + file]),
]);
const bodies = new Map(await Promise.all([...assets].map(async ([url, path]) =>
  [url, await readFile(new URL(path, import.meta.url))])));
const chrome = await chromium.launch({ headless: true, executablePath: process.env.APPSTORE_CHROMIUM_PATH });
try {
  const page = await chrome.newPage();
  let deprecated = false;
  let visits = 0;
  let requests = 0;
  await page.route('**/*', async route => {
    const { origin, pathname } = new URL(route.request().url());
    const url = origin + pathname;
    const body = bodies.get(url);
    if (body) return route.fulfill({ body, contentType: url.endsWith('.js') ? 'text/javascript' : 'text/html' });
    const json = data => route.fulfill({ json: data });
    if (url === wallet + '/runtime-config.json') return json(config);
    if (url === destination) {
      visits++;
      return route.fulfill({ body: 'Application landing page', contentType: 'text/plain' });
    }
    if (url === rpc) {
      const headers = { 'access-control-allow-origin': wallet, 'access-control-allow-headers': 'content-type',
        'access-control-allow-methods': 'POST' };
      if (route.request().method() === 'OPTIONS') return route.fulfill({ status: 204, headers });
      const { method, id, params } = route.request().postDataJSON();
      requests++;
      let result;
      switch (method) {
        case 'eth_chainId': result = '0x1a4'; break;
        case 'eth_getBlockByNumber': result = {
          '0x0': { number: '0x0', hash: genesis }, '0xc': { number: '0xc', hash: finalized },
          finalized: { number: '0xc', hash: finalized }, latest: { number: '0xd', hash: latest },
        }[params[0]]; break;
        case 'eth_getCode': result = runtime; break;
        case 'eth_call':
          result = params[0].data.length === 74
            ? '0x' + word(registry) + codeHash.slice(2) + word(1) + word(2) + word(0) + word(deprecated ? 0 : 1)
            : '0x' + word(2) + word(1).repeat(3);
          break;
        default: assert.fail('Unexpected Wallet RPC method ' + method);
      }
      return route.fulfill({ headers, json: { jsonrpc: '2.0', id, result } });
    }
    if (url === appstore + '/v1/apps') return json({ items: [canonical] });
    if (url === appstore + '/v1/apps/' + serviceId) return json({ application });
    if (url === appstore + '/v1/app-history/' + serviceId) {
      return json({ items: [{ record: { ...canonical, version: 1 }, state: 'superseded' }] });
    }
    return route.fulfill({ status: 404 });
  });
  await page.goto(appstore + '/#/registered');
  await page.getByRole('link', { name: 'View details' }).click();
  await page.locator('main').getByRole('link', { name: 'Historical versions' }).click();
  await page.getByRole('heading', { name: 'Version 1 · superseded' }).waitFor();
  assert.equal(await page.getByRole('link', { name: 'Open in 420Wallet' }).count(), 0);
  await page.getByRole('link', { name: 'Registry details' }).click();
  await page.getByRole('link', { name: 'Open in 420Wallet' }).click();
  const proceed = page.getByRole('button', { name: 'Continue to website' });
  await proceed.waitFor();
  assert.equal(visits, 0, 'Wallet did not automatically continue');
  assert.ok(requests > 0, 'Wallet independently read Registry state');
  deprecated = true;
  await proceed.click();
  await page.getByRole('status').getByText('Application is inactive or deprecated.').waitFor();
  assert.equal(visits, 0, 'click rechecked service status');
  deprecated = false;
  await page.reload();
  await proceed.waitFor();
  await Promise.all([page.waitForURL(destination), proceed.click()]);
  assert.equal(visits, 1);
  console.log('PASS: Chromium discovery, historical detail, Wallet review, click-time revocation and explicit navigation');
} finally {
  await chrome.close();
}
