import { execFileSync, spawnSync } from 'node:child_process';
import { writeFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

const ui = new URL('../', import.meta.url);
const mode = process.argv[2];
function capture() {
  const script = fileURLToPath(new URL('scripts/hardware.ps1', ui));
  return JSON.parse(
    execFileSync(
      'powershell.exe',
      ['-NoProfile', '-NonInteractive', '-ExecutionPolicy', 'Bypass', '-File', script],
      { encoding: 'utf8', windowsHide: true, stdio: ['ignore', 'pipe', 'inherit'] },
    ),
  );
}

if (mode === 'refresh') {
  if (process.platform !== 'win32') throw new Error('Refresh the reference snapshot on the Windows laptop.');
  writeFileSync(new URL('src/app/reference-hardware.json', ui), JSON.stringify(capture(), null, 2) + '\n');
} else {
  const pages = mode === 'pages';
  const git = spawnSync('git', ['rev-parse', '--verify', 'HEAD'], { cwd: ui, encoding: 'utf8' });
  const commit = git.stdout?.trim() || '';
  const build = { date: new Date().toISOString(), commit: /^[\da-f]{40,64}$/.test(commit) ? commit : '' };
  const args = ['build', '--define', 'GHOST_BUILD=' + JSON.stringify(build)];
  if (mode === 'linux' || (mode === 'local' && process.platform === 'linux'))
    args.push('--browser', 'src/main.linux.ts');
  if (pages) args.push('--configuration', 'production,demo');
  if (!pages && process.platform === 'win32')
    args.push('--define', 'GHOST_HARDWARE=' + JSON.stringify(capture()));
  const ng = fileURLToPath(new URL('node_modules/@angular/cli/bin/ng.js', ui));
  const result = spawnSync(process.execPath, [ng, ...args, ...process.argv.slice(3)], {
    cwd: ui,
    stdio: 'inherit',
  });
  if (result.error) throw result.error;
  process.exitCode = result.status ?? 1;
}
