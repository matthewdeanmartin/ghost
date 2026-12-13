import { chromium } from 'playwright-core';
import { writeFile } from 'node:fs/promises';
import { performance } from 'node:perf_hooks';
import { setTimeout as sleep } from 'node:timers/promises';

// A fixed local navigation and disclosure, independent of Internet speed.
const [file] = process.argv.slice(2);
const browser = await chromium.launch({ channel: 'msedge' });
try {
  const page = await browser.newPage({ viewport: { width: 1280, height: 800 } });
  page.setDefaultTimeout(5000);
  const samples = [];
  for (let i = -3; i < 40; i++) {
    const start = performance.now();
    await page.goto('http://127.0.0.1:8788/bench/bees.html');
    const open = performance.now();
    await page.evaluate(async () => {
      const summary = document.querySelector('article details summary');
      summary.click();
      summary.scrollIntoView();
      if (!summary.parentElement.open) throw Error('closed disclosure');
      await new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done)));
    });
    const end = performance.now();
    if (i >= 0) samples.push([open - start, end - open, end - start]);
    await sleep(100);
  }
  await writeFile(file, JSON.stringify(samples), { flag: 'wx' });
} finally {
  await browser.close();
}
