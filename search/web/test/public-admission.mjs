import assert from 'node:assert/strict';
import {chromium} from 'playwright';

const [base, publicQuery, privateQuery, publicMarker, ...privateMarkers] = process.argv.slice(2);
const executablePath = process.env.SEARCH_CHROMIUM_EXECUTABLE;
const browser = await chromium.launch(executablePath ? {executablePath, args:['--single-process', '--no-zygote']} : {});
try {
  const page = await browser.newPage();
  const logs = [];
  page.on('console', message => logs.push(message.text()));
  page.on('pageerror', error => logs.push(error.message));
  await page.goto(base);
  const input = page.locator('#search-input');
  const results = page.locator('#route-content');
  const submit = page.locator('#global-search button');
  for (const [query, expected] of [[publicQuery, publicMarker],[privateQuery, 'No matching public results']]) {
    await input.fill(query);
    await submit.click();
    await results.getByText(expected,{exact:false}).first().waitFor();
    const rendered = await results.innerHTML();
    assert.ok(rendered.includes(expected), 'expected Search result state');
    for (const marker of privateMarkers) {
      assert.ok(!rendered.includes(marker), 'private marker leaked into Search DOM');
    }
  }
  await page.getByRole('link', {name:'Capabilities'}).click();
  await results.getByText('Town discovery is deferred for Genesis Search.', {exact:true}).waitFor();
  assert.equal(await page.locator('[data-domain="public_town"]').count(), 0);
  for (const query of ['domain:public_town probe', '420town:probe']) {
    await input.fill(query);
    const response = page.waitForResponse(response => new URL(response.url()).pathname === '/v1/search');
    await submit.click();
    assert.equal((await response).status(), 400);
    await results.getByRole('status').getByText('Town discovery is deferred for Genesis Search', {exact:true}).waitFor();
    assert.equal(await results.locator('.result').count(), 0);
  }
  assert.ok(logs.every(line => privateMarkers.every(marker => !line.includes(marker))),
    'private marker found in browser logs');
  console.log('Rendered public control and withheld private Search results and browser logs');
} finally {
  await browser.close();
}
