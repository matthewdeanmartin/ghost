// Synthetic review cases. Render local mock screens with no outside requests.
import { chromium } from 'playwright-core';
import { join } from 'node:path';
import { mkdir } from 'node:fs/promises';
const dir = process.argv[2];
if (!dir) throw Error('Choose a scratch directory');
await mkdir(dir, {recursive:true});
const pages = [
  '<nav>← &nbsp; Team chat　 ·　 ☎　　 ⋮</nav><p>Did you see the new build?</p><p class="mine">It passed!</p><footer>Type a message …　　　 ➤</footer>',
  '<nav>‹ &nbsp; Activity　　　 Today　 •••</nav><h2>Morning run</h2><strong>5.02 km</strong><p>28:15　　 5:38 /km</p><footer>Home　　　 History　　　 Settings</footer>',
  '<nav>←　→　↻　　🔒　 example.org</nav><h2>Weather</h2><strong>☀　72°</strong><p>Tomorrow　　　 68°</p><footer>‹　　　 ＋　　　 □　　 ⋮</footer>',
  '<nav>Settings　　　　　　　　 ×</nav><h2>Display</h2><p>Brightness　　 ━━━●━━</p><p>Night mode　　　 ◯</p><footer>Cancel　　　　　　 Apply</footer>',
  '<article>ME AT 8 AM<div>😴</div>ALREADY READY FOR BED</article>',
  '<article>WHEN THE TESTS PASS<div>😱</div>ON THE FIRST TRY</article>',
  '<article>JUST ONE MORE TAB<div>🫠</div>MY RAM AT 99%</article>',
  '<article>ME AFTER A 5K<div>🏃</div>WHERE IS THE PIZZA?</article>',
];
const browser = await chromium.launch({channel:'msedge'});
try {
  const page = await browser.newPage({viewport:{width:448,height:384}});
  for (const [i,html] of pages.entries()) {
    await page.setContent(`<style>
    body{margin:0;font:21px Arial;background:#f4f7fb}nav,footer{background:#24537b;color:white;padding:18px}footer{position:absolute;bottom:0;width:100%}p,h2,strong{margin:20px}p{background:#dde4ec;border-radius:14px;padding:14px}.mine{margin-left:110px;background:#d2efdc}strong{font-size:44px}
    article{text-align:center;background:#101016;color:white;font:34px Impact,Arial;line-height:60px;height:100vh}div{background:#fbd183;font:160px/264px 'Segoe UI Emoji'}
    </style>${html}`);
    await page.screenshot({path:join(dir,'mock'+(i+1)+'.png')});
  }
} finally { await browser.close(); }
