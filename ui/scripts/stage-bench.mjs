import { copyFile, mkdir, readFile, writeFile } from 'node:fs/promises';
import { renderBees, renderScaling } from './bee-report.mjs';

const local = process.argv[2] === 'local';
const pages = new URL(
  local ? '../../src/internal/web/webui/dist/' : '../dist/pages/',
  import.meta.url,
);
const docs = new URL('../../docs/', import.meta.url);
const bench = new URL('bench/', pages);
await mkdir(bench, { recursive: true });
await copyFile(new URL('bees.css', import.meta.url), new URL('bees.css', bench));
if (!local) await copyFile(new URL('sitemap.xml', docs), new URL('sitemap.xml', pages));
await copyFile(
  new URL('../src/app/design/tokens.css', import.meta.url),
  new URL('tokens.css', bench),
);
const nav = `<nav aria-label="Benchmark reports" style="display:flex;flex-wrap:wrap;gap:1rem;padding:1rem;font:600 14px system-ui">
  <a href="../">Ghost</a><a href="./">Lenovo · Ghost Bench</a>
  <a href="frontier.html">Lenovo frontier</a><a href="report.html">Lenovo answers</a>
  <a href="bees.html">All Bees</a><a href="scaling.html">CPU and GPU</a><a href="transfers.html">Lenovo · first five Bees</a><a href="pilot.html">Tiny Bees · pilot</a>
</nav>`;
for (const name of ['index.html', 'frontier.html', 'report.html']) {
  const original = new URL(name, docs);
  let html = await readFile(original, 'utf8');
  // Keep the original archive intact. The admin CSP requires an external
  // script for the historical chart's tooltip and theme control.
  if (name === 'frontier.html') {
    const script = html.match(/<script>([\s\S]*?)<\/script>/);
    if (!script) throw new Error('Expected a script in the Lenovo chart');
    const toggle = `document.querySelector('.tog').addEventListener('click', () => {
      const root = document.documentElement;
      root.dataset.theme = root.dataset.theme === 'dark' ? 'light' : 'dark';
    });`;
    await writeFile(new URL('frontier.js', bench), script[1] + '\n' + toggle);
    html = html
      .replace(script[0], '<script src="frontier.js"></script>')
      .replace(/ onclick="[^"]*"/, '');
  }
  await writeFile(new URL(name, bench), html.replace('<body>', '<body>' + nav));
  if (!local && name !== 'index.html') await copyFile(original, new URL(name, pages));
}
await writeFile(new URL('scaling.html', bench), await renderScaling(nav));
await writeFile(new URL('bees.html', bench), await renderBees(nav, 'all'));
await writeFile(new URL('transfers.html', bench), await renderBees(nav, 'transfers'));
await writeFile(new URL('pilot.html', bench), await renderBees(nav, 'pilot'));
