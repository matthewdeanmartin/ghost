// Smoke-test the published artifact using a plain subdirectory server with no SPA fallback.
import assert from 'node:assert/strict';
import { createServer } from 'node:http';
import { readFile } from 'node:fs/promises';
import { chromium } from 'playwright-core';
import { MODULES, titleOf } from '../src/app/modules.ts';
import hp from '../../models/hp-mini/hardware.json' with { type: 'json' };
import hardware from '../src/app/reference-hardware.json' with { type: 'json' };

const root = new URL('../dist/pages/', import.meta.url);
const server = createServer(async (req, res) => {
  const path = new URL(req.url, 'http://localhost').pathname;
  if (!path.startsWith('/ghost/')) {
    res.writeHead(404).end();
    return;
  }
  const relative = path.slice(7) + (path.endsWith('/') ? 'index.html' : '');
  try {
    const data = await readFile(new URL(relative, root));
    const types = {
      js: 'text/javascript',
      css: 'text/css',
      html: 'text/html',
      svg: 'image/svg+xml',
      ico: 'image/x-icon',
    };
    res
      .writeHead(200, {
        'Content-Type': types[relative.split('.').pop()] ?? 'application/octet-stream',
      })
      .end(data);
  } catch {
    res.writeHead(404).end();
  }
});
let base = process.env.PAGES_TEST_URL;
if (!base) {
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));
  base = 'http://127.0.0.1:' + server.address().port + '/ghost/';
}
let browser;
try {
  browser = await chromium.launch({
    channel: process.env.BROWSER_CHANNEL ?? (process.platform === 'win32' ? 'msedge' : 'chrome'),
  });
  const page = await browser.newPage();
  const errors = [];
  page.on('pageerror', (e) => errors.push(e.message));
  page.on('response', (r) => {
    if (r.status() >= 400) errors.push(r.status() + ' ' + r.url());
  });
  await page.route('**/*', async (route) => {
    const request = route.request();
    if (
      request.method() === 'GET' &&
      request.url().startsWith(base) &&
      !new URL(request.url()).pathname.includes('/api/')
    ) {
      await route.continue();
    } else {
      errors.push(request.method() + ' ' + request.url());
      await route.abort();
    }
  });
  const goto = async (path) => {
    await page.goto(base + '#/' + path);
    await page.locator('main h1').first().waitFor();
    assert.equal(await page.locator('main .err').count(), 0, path);
  };
  for (const module of MODULES) {
    for (const view of module.pages.length ? module.pages : [{ path: module.path }]) {
      await goto(view.path);
      await page.waitForFunction((title) => document.title === title, titleOf(module, view.label));
      assert.equal(await page.locator('main .err').count(), 0, view.path);
    }
  }
  await goto('settings');
  await page.getByRole('heading', {name:'Available services'}).waitFor();
  assert.equal(await page.locator('.feature button:disabled').count(),4);
  await page.getByRole('heading',{name:'OpenRouter expenses'}).waitFor();
  assert(await page.getByRole('button',{name:'Save',exact:true}).isDisabled());
  assert(await page.getByLabel('OpenRouter key').isDisabled());
  await page.getByRole('heading',{name:'Who does what now'}).waitFor();
  await page.getByRole('cell',{name:'Recommending books'}).waitFor();
  await goto('ghost/caretaker');
  await page.waitForURL('**/#/caretaker/notebook');
  await page.getByText(/Clearing that one folder buys the space back/).waitFor();
  await goto('caretaker/memory');
  await page.getByText('3 of 60 in use').waitFor();
  assert(await page.getByRole('button',{name:'Remember this'}).isDisabled());
  await goto('caretaker/charter');
  await page.getByText(/You are called Luna here/).waitFor();
  await goto('hive/bees');
  await page.getByRole('heading',{name:'Book picker'}).waitFor();
  await goto('harness/hosted');
  await page.getByText('openai/gpt-6-luna',{exact:true}).waitFor();
  await page.getByRole('combobox').first().selectOption('workspace');
  assert.equal(await page.locator('nav .children a').count(), MODULES.flatMap(m => m.pages).length);
  await goto('observe/sensors');
  await page.getByRole('link',{name:'winget_outdated'}).waitFor();
  const sensors = await page.locator('main td.mono a').allTextContents();
  for (const id of ['winget_outdated','identity_backup','calibre_inventory','immich_inventory','linux_cpu','linux_memory','linux_disk','linux_thermal']) {
    assert(sensors.includes(id), id);
  }
  for (const name of sensors) {
    await goto('observe/sensors/' + name);
    await page.getByRole('heading',{name, exact:true}).waitFor();
    await page.locator('table.readings .pick').first().waitFor();
    assert.equal(await page.locator('main .err').count(),0,name);
  }
  await goto('work/runbooks?sensor=winget_outdated');
  await page.getByText(/Ghost cannot approve/).waitFor();
  await page.getByRole('link',{name:/See the latest recorded packages/}).click();
  await page.getByText('7zip.7zip',{exact:true}).waitFor();
  assert.equal(await page.locator('main section tbody tr').count(),3);
  await goto('harness/backups');
  for (const theme of ['workspace','mainframe','workspace']) {
    await page.getByRole('combobox').first().selectOption(theme);
    await page.getByRole('heading',{name:'Destinations'}).waitFor();
    assert(await page.getByRole('button',{name:'Desk',exact:true}).isDisabled());
    assert(await page.locator('g-backups').evaluate(el => el.scrollWidth <= el.clientWidth + 2));
  }
  await page.getByText('Includes memory',{exact:true}).waitFor();
  await page.getByText('Documents only',{exact:true}).waitFor();
  await page.getByText(/Archives and likely account exports excluded/).waitFor();
  assert(await page.getByRole('button',{name:'Back up now'}).isDisabled());
  await page.getByRole('heading',{name:'Categories'}).waitFor();
  assert.equal(await page.locator('g-backups select').count(),0);
  await page.getByText('Orchard plan.pdf',{exact:true}).waitFor();
  assert(await page.getByRole('button',{name:'Orchard plan.pdf'}).isDisabled());
  await page.getByRole('button',{name:'Encrypted example'}).click();
  await page.getByText('identity-recovery.key',{exact:true}).waitFor();
  assert(await page.getByRole('button',{name:'Back up now'}).isDisabled());
  await goto('harness/picker');
  await page.getByRole('heading',{name:'Granite 4.1 3B'}).waitFor();
  await goto('ghost/memory');
  const note = page.locator('g-memory article.entry p').first();
  await note.waitFor();
  assert(await note.evaluate(p => p.getBoundingClientRect().left - p.parentElement.getBoundingClientRect().left >= 12));
  await page.getByRole('link',{name:'Help with memory'}).click();
  await page.locator('g-guide section').getByText(/Pin a short message/).waitFor();
  await goto('chat?thread=reading');
  await page.getByText(/After each story/).waitFor();
  await goto('ghost/garden');
  await page.getByRole('heading',{name:'Garden pin'}).waitFor();
  await page.getByRole('button',{name:'Replay Granite’s garden experiments'}).click();
  await page.getByText('A flower sketch for you',{exact:true}).waitFor();
  assert.equal(await page.locator('g-garden .labels strong').count(), 3);
  await page.getByRole('button', {name:'All moves', exact:true}).click();
  await page.getByRole('button', {name:'Visit 1', exact:true}).click();
  await page.getByText('poppy watered.', {exact:true}).waitFor();
  await page.getByRole('button',{name:'Back to garden'}).click();
  await page.getByRole('heading',{name:'Garden pin'}).waitFor();
  assert(await page.getByRole('button',{name:'Pause visits'}).isDisabled());
  await page.getByLabel('Search collected cards').fill('leaf-1');
  await page.getByText('Seeds can travel by wind.',{exact:true}).waitFor();
  await goto('system-info');
  await page.getByText('Demo · hardware snapshots').waitFor();
  await page.getByText(hardware.processors[0].name, { exact: false }).first().waitFor();
  for (const gpu of hardware.graphics)
    await page.getByRole('heading', { name: gpu.name }).waitFor();
  assert.equal(
    await page.locator('main tbody tr').count(),
    hardware.disks.reduce((total, disk) => total + disk.partitions.length, 0),
  );
  await page.getByLabel('Hardware snapshot').selectOption('hp');
  await page.getByText(hp.model, { exact: false }).first().waitFor();
  assert.equal(await page.locator('main tbody tr').count(),
    hp.disks.reduce((n, d) => n + d.partitions.length, 0));
  const footer = page.getByRole('contentinfo');
  await footer.getByText('Not associated with Lenovo or NVidia', { exact: true }).waitFor();
  const built = await footer.locator('time').getAttribute('datetime');
  assert.equal(new Date(built).toISOString(), built);
  const repo = 'https://github.com/matthewdeanmartin/ghost';
  const commitLink = await footer.locator('a:has(code)').getAttribute('href');
  const commit = commitLink.slice((repo + '/commit/').length);
  assert.match(commit, /^[a-f0-9]{40}$/);
  assert.equal(commitLink, repo + '/commit/' + commit);
  if (process.env.GITHUB_SHA) assert.equal(commit, process.env.GITHUB_SHA);
  assert.equal(await footer.getByRole('link', { name: 'Source' }).getAttribute('href'), repo);
  assert.equal(
    await footer.getByRole('link', { name: 'MIT License' }).getAttribute('href'),
    repo + '/blob/' + commit + '/LICENSE',
  );
  await goto('');
  await page.getByText('Demo · simulated data').waitFor();
  for (const theme of ['workspace', 'mainframe']) {
    await page.getByRole('combobox').selectOption(theme);
    await goto('help/database');
    const diagram = page.locator('g-database');
    const chooser = diagram.getByLabel(/Explore .* tables/);
    assert.equal(await chooser.inputValue(), 'finding');
    await diagram.locator('.outgoing button').filter({hasText:'reading'}).click();
    await diagram.locator('.focus').getByRole('heading',{name:'reading',exact:true}).waitFor();
    assert.equal(await chooser.inputValue(), 'reading');
    await chooser.selectOption('finding');
    await diagram.getByRole('cell',{name:'finding.waking_id',exact:true}).waitFor();
    await diagram.getByRole('cell',{name:'reading.id',exact:true}).waitFor();
    await page.setViewportSize({width:390,height:844});
    await chooser.selectOption('run');
    await diagram.locator('.focus').getByRole('heading',{name:'run',exact:true}).waitFor();
    assert(await diagram.locator('.diagram').evaluate(el => el.scrollWidth <= el.clientWidth));
    await page.setViewportSize({width:1280,height:720});
    await goto('');
    await page.getByRole('link', { name: /Latest job plan/ }).click();
    await page.getByText('already observed today').waitFor();
    assert.equal(await page.getByText('sensor/startup_items').isVisible(), true);
    await goto('');
  }
  await page.reload();
  assert.equal(await page.getByRole('combobox').inputValue(), 'mainframe');
  await page.locator('.news').getByRole('link', { name: 'docker_cpu' }).click();
  await page.locator('h1').filter({ hasText: 'docker_cpu' }).waitFor();
  await page.locator('g-by a').first().click();
  await page.getByText('what the bot was told', { exact: true }).waitFor();
  await page.reload();
  await page.getByRole('button', { name: 'Exact text' }).click();
  await page.locator('pre.prompt').first().waitFor();
  await goto('work/wakings/104');
  await page.getByRole('link', { name: 'Read this letter' }).click();
  await page.getByRole('heading', { name: 'Reading letter from this run' }).waitFor();
  await page
    .locator('.letter')
    .getByText('The Time Machine — H. G. Wells', { exact: false })
    .waitFor();
  await goto('work/runs/wakeup-29');
  await page.locator('.mapwrap a[href="#/ghost/mail"]').click();
  await page.getByText('The import is in. One worker is still busy.', { exact: true }).waitFor();
  await page.goBack();
  await page.locator('.mapwrap svg').waitFor();
  for (const [path, label] of [
    ['work/approvals', 'approve'],
    ['observe/findings', 'worth it'],
    ['work/suggestions', 'Not interested'],
  ]) {
    await goto(path);
    const button = page.getByRole('button', { name: label, exact: true }).first();
    await button.waitFor();
    assert(await button.isDisabled());
    const original = await page.locator('main').innerText();
    await button.evaluate((el) => el.click());
    await page.reload();
    await button.waitFor();
    assert.equal(await page.locator('main').innerText(), original);
  }
  await goto('work/approvals?state=all');
  await page.getByText('Started the Immich stack.', { exact: false }).first().waitFor();
  for (const name of ['approve', 'reject', 'defer', 'undecide']) {
    assert(await page.getByRole('button', { name, exact: true }).first().isDisabled(), name);
  }
  await goto('findings');
  await page.waitForURL('**/#/observe/findings');
  await goto('observe/findings?severity=critical');
  await page.getByText('No findings yet.').waitFor();
  await goto('harness/model');
  await page.getByText(/Expected model and context verified/).waitFor();
  const runtime = page.getByRole('region', { name: 'llama.cpp runtime' });
  await runtime.getByText('b12774-171527522', { exact: true }).waitFor();
  await runtime.getByText('28/28').waitFor();
  await runtime.getByRole('button', { name: 'Check again' }).click();
  await page.locator('main a[href="bench/bees.html"]').click();
  await page.getByRole('heading', { name: 'Bee Bench · All CPU models' }).waitFor();
  const expectFastRight = async () => {
    const points = await page
      .locator('svg circle')
      .evaluateAll((nodes) => nodes.map((n) => Number(n.getAttribute('cx'))));
    assert(points.length > 1 && points[0] > points.at(-1));
    assert.deepEqual(
      points,
      points.toSorted((a, b) => b - a),
    );
    const ticks = await page
      .locator('.tick')
      .evaluateAll((nodes) =>
        nodes.map((n) => [Number(n.getAttribute('x')), parseFloat(n.textContent)]),
      );
    const seconds = ticks.sort(([a], [b]) => a - b).map(([, s]) => s);
    assert.equal(seconds.at(-1), 0);
    assert(seconds.every((s, i) => !i || s < seconds[i - 1]));
  };
  await expectFastRight();
  assert.equal(
    (await page.locator('article').count()) + (await page.locator('section > .trial').count()),
    26,
  );
  await page.getByRole('link', { name: 'CPU and GPU' }).click();
  await page.getByRole('heading', { name: 'CPU threads and Intel graphics' }).waitFor();
  await expectFastRight();
  for (const id of ['gemma4', 'qwen35']) {
    await page.locator('article#' + id + '-8-0-1-isolated').waitFor({ state: 'attached' });
  }
  assert((await page.locator('article').count()) >= 6);
  await page.locator('article .trial .trial blockquote').first().waitFor();
  await page.getByRole('link', { name: 'Lenovo · first five Bees' }).click();
  await page.getByRole('heading', { name: 'Bee Bench · Lenovo models on CPU' }).waitFor();
  await expectFastRight();
  assert.equal(await page.locator('article').count(), 5);
  assert.equal(await page.locator('.trial').count(), 180);
  await page.locator('.trial blockquote').first().waitFor();
  assert.equal(await page.locator('details').count(), 0);
  await page.getByRole('link', { name: 'Tiny Bees · pilot' }).click();
  await expectFastRight();
  assert.equal(await page.locator('article').count(), 9);
  await page.getByRole('link', { name: 'Lenovo · Ghost Bench' }).click();
  await page.getByRole('link', { name: 'Lenovo frontier' }).click();
  await page.locator('.pt[tabindex="0"]').first().waitFor();
  await page.locator('.tog').click();
  assert(await page.locator('html').getAttribute('data-theme'));
  for (const path of ['bench/', 'bench/report.html', 'frontier.html', 'report.html']) {
    const response = await page.goto(base + path);
    assert.equal(response.status(), 200);
  }
  assert.deepEqual(errors, []);
  console.log(
    'Shared routes, letter tour, refresh, filters, disabled decisions and benchmark URLs passed at ' +
      base,
  );
} finally {
  await browser?.close();
  if (server.listening) server.close();
}
