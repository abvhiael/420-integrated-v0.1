import assert from 'node:assert/strict';
import {chromium} from 'playwright';

const [base, query] = process.argv.slice(2);
const executablePath = process.env.SEARCH_CHROMIUM_EXECUTABLE;
const browser = await chromium.launch(executablePath ? {executablePath, args:['--single-process', '--no-zygote']} : {});
try {
  const page = await browser.newPage();
  await page.goto(base);
  const input = page.locator('#search-input');
  const submit = page.locator('#global-search button');
  const more = page.getByRole('button', {name:'Load more'});
  const restart = page.getByRole('button', {name:'Restart search'});
  const results = page.locator('.organic-section .result-title');
  const banner = page.locator('.snapshot-banner strong');
  const searchResponse = () => page.waitForResponse(response => new URL(response.url()).pathname === '/v1/search');
  const search = async () => {
    const response = searchResponse();
    await submit.click();
    return response;
  };

  await input.fill(query);
  assert.equal((await search()).status(), 200);
  await more.waitFor();
  assert.equal(await results.count(), 25);
  assert.match(await banner.innerText(), /Safe 100 · Finalized unavailable/);
  const firstTitles = await results.allTextContents();
  const next = searchResponse();
  await more.click();
  const second = await next;
  assert.equal(second.status(), 200);
  const replay = await page.request.get(second.url());
  assert.equal(replay.status(), 200);
  const keys = payload => payload.results.map(result => result.id);
  assert.deepEqual(keys(await replay.json()), keys(await second.json()));
  await page.getByText('27 shown', {exact:true}).waitFor();
  const stitched = await results.allTextContents();
  assert.deepEqual(stitched.slice(0, 25), firstTitles);
  assert.equal(new Set(stitched).size, 27);

  await search();
  await more.waitFor();
  assert.equal((await page.request.post(base + '/fixture/reorg')).status(), 204);
  const stalePage = searchResponse();
  await more.click();
  assert.equal((await stalePage).status(), 409);
  await restart.waitFor();
  assert.equal(await results.count(), 0);
  await restart.click();
  await more.waitFor();
  assert.equal(await results.count(), 25);
  assert.ok((await results.allTextContents()).every(title => title.includes('replacement')));

  assert.equal((await page.request.post(base + '/fixture/mid-query')).status(), 204);
  assert.equal((await search()).status(), 409);
  await restart.waitFor();
  assert.equal(await results.count(), 0);
  await restart.click();
  await more.waitFor();
  assert.match(await banner.innerText(), /Safe 100 · Finalized 100/);
  console.log('Verified stable page replay, same-height reorg rejection, mid-query rejection and browser recovery');
} finally {
  await browser.close();
}
