import { copyFile, mkdir } from 'node:fs/promises';

const pages = new URL('../dist/pages/', import.meta.url);
const docs = new URL('../../docs/', import.meta.url);
await mkdir(new URL('bench/', pages), { recursive: true });
for (const name of ['index.html', 'frontier.html', 'report.html']) {
  await copyFile(new URL(name, docs), new URL('bench/' + name, pages));
  if (name !== 'index.html') await copyFile(new URL(name, docs), new URL(name, pages));
}
