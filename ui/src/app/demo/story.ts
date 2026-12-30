// An authored week, shared by Today, history, correspondence and the evidence views.
import type {
  CacheRow,
  DiaryEntry,
  Finding,
  HistorySeries,
  Proposal,
  Run,
  RunDetail,
  SensorDetail,
  Shell,
  WakingDetail,
  WakingRow,
} from '../api/types';

export const model = 'Granite 4.1 3B';
export const voice = 'v3-household';
export const now = '2026-04-18T12:00:00Z';
const hour = 3_600_000;
function time(hoursAgo: number, seconds = 0): string {
  return new Date(Date.parse(now) - hoursAgo * hour + seconds * 1000).toISOString();
}
export const shell: Shell = {
  avatar: 'Lenovo Ghost', shortName: 'Ghost', machineModel: 'ThinkPad X1 Extreme',
  up: true,
  loaded: model,
  configured: model,
  ctx: 5120,
  mismatch: false,
  voice,
  probeError: '', voiceOk: true,
  ladder: '0.0 → 0.3',
  maxTokens: 768,
  reflection: true,
  cloud: '', lastRunModel: model,
  lastRunVoice: voice,
  realm: 'demo',
  canary: false,
  otherUrl: '',
};
// Authored examples only. No inventory or readings from a real installation.
const samples: Record<string, [string, string]> = {
  winget_outdated:['2','Three apps have known upgrades'],
  identity_backup:['1','Readable USB connected. Two snapshots verified.'],
  updates_pending:['2','One Windows update awaits a restart'],
  battery:['0','84% charged on mains power'],
  uptime:['0','Running for three days'],
  memory:['0','6 GB available'],
  cpu_load:['1','Processor utilization is 19%'],
  thermal:['1','Processor temperature is 54 °C'],
  smart:['2','No disk failure prediction reported'],
  battery_health:['2','A full charge holds 88% of what it did when new'],
  hardware_errors:['2','No hardware errors in the last 30 days'],
  service_list:['1','Four services running, two reachable from the network'],
  disk_usage:['0','The system drive is 93% full'],
  disk_growth:['1','Median growth is 1 GB per day'],
  process_list:['1','The thumbnail worker is the busiest process'],
  startup_items:['2','No changes to startup programs'],
  appx_inventory:['2','No new packaged apps'],
  browser_novelty:['2','No new browser extensions'],
  network_profiles:['1','One private connection'],
  firewall:['1','All firewall profiles enabled'],
  defender:['1','Real-time protection enabled'],
  harness:['0','Reflection completed on the resident model'],
  docker_state:['1','Four containers running'],
  docker_desktop:['1','Engine responding'],
  docker_disk:['1','6 GB of build cache'],
  calibre_web:['1','Book library responding'],
  calibre_inventory:['on demand','Book library service and database declared'],
  immich_inventory:['on demand','Photo service and worker declared'],
  linux_cpu:['every observation','Linux example · Processor utilization is 12%'],
  linux_memory:['every observation','Linux example · 48% of memory available'],
  linux_disk:['every observation','Linux example · 72 GB writable space remaining'],
  linux_thermal:['every observation','Linux example · Processor temperature is 48 °C'],
  immich_release:['1','Photo service version checked'],
};
const updates = [
  {id:'7zip.7zip',name:'7-Zip',installed:'23.01',available:'24.09',source:'winget'},
  {id:'Microsoft.WSL',name:'Windows Subsystem for Linux',installed:'2.2.4',available:'2.3.2',source:'winget'},
  {id:'Example.Notebook',name:'Example Notebook',installed:'1.3',available:'1.4',source:'winget'},
];
export const sensors = ['docker_cpu', 'disk', 'model_gpu', 'immich', ...Object.keys(samples)];
export function observed(name:string,index:number) {
  if (samples[name]?.[0] === 'on demand') return index === 2;
  return samples[name]?.[0] !== '2' || index % 4 === 0;
}
export const runs: Run[] = Array.from({ length: 29 }, (_, index) => ({
  runId: 'wakeup-' + (29 - index).toString().padStart(2, '0'),
  trigger: index === 2 ? 'manual' : 'schedule',
  outcome: 'ok',
  note:
    ['Photo import and disk check', 'Immich answered its health check', 'Immich needs a restart'][index] ??
    'Routine watch',
  startedAt: time(index * 6),
  endedAt: time(index * 6, 150),
  readings: sensors.filter(name => observed(name,index)).length,
  findings: index === 0 ? 2 : Number(index === 2 || index === 4),
  letters: index === 0 ? 2 : Number(index === 2),
  voids: 0,
  model,
  voice,
}));
export const latest = runs[0];
const cpuText =
  'The photo worker is still busy after the import finished. I would check the thumbnail queue before restarting it.';
const diskText = 'The system drive has 18 GB free. Docker reports 6 GB of rebuildable cache.';
const restartText = 'Immich stopped answering its local ping.';
const earlierDisk = 'The system drive dipped to 19 GB free during photo import.';
const whyCPU = 'The worker used 49%, 53% and 52% of one core. Its previous 90th percentile was 12%.';
const baseFinding = {
  runId: latest.runId,
  trigger: latest.trigger,
  temp: 0,
  attempt: 1,
  voice,
  voided: false,
  severity: 'warning',
  stance: 'tell',
  response: 'describe_only',
  createdAt: time(0, 130),
  label: '',
};
export const findings: Finding[] = [
  {
    ...baseFinding,
    id: 3,
    sensor: 'docker_cpu',
    body: cpuText,
    because: whyCPU,
    model,
    wakingId: 102,
    rule: '',
  },
  {
    ...baseFinding,
    id: 2,
    sensor: 'disk',
    body: diskText,
    because: 'disk: 18 GB free. docker_disk: 6 GB reclaimable.',
    model: '',
    wakingId: 0,
    rule: 'disk.low',
    response: 'prune_docker',
  },
  {
    ...baseFinding,
    id: 1,
    runId: runs[2].runId,
    trigger: 'manual',
    sensor: 'immich',
    body: restartText,
    because: 'immich: server ping failed',
    model: '',
    wakingId: 0,
    rule: 'immich.not_answering',
    response: 'restart_immich',
    createdAt: time(12, 130),
    label: 'yes',
  },
  {
    ...baseFinding,
    id: 4,
    runId: runs[4].runId,
    sensor: 'disk',
    body: earlierDisk,
    because: 'disk: 19 GB free.',
    model: '',
    wakingId: 0,
    rule: 'disk.low',
    response: 'prune_docker',
    createdAt: time(24, 130),
  },
];
export const evidence = 'The next wake-up found three healthy containers and received a pong.';
export const proposals: Proposal[] = [
  {
    id: 2,
    findingId: 2,
    runId: latest.runId,
    kind: 'operator_action',
    action: 'docker_prune_build_cache',
    rationale: 'Review the 6 GB of build cache before the next photo batch.',
    params: '{}',
    createdAt: time(0, 130),
    expiresAt: time(-24),
    decision: '',
    decidedAt: '',
    note: '',
    sensor: 'disk',
    severity: 'warning',
    finding: diskText,
    rationaleHash: 'abc123f09b31',
    doneAt: '',
    doneNote: '',
  },
  {
    id: 1,
    findingId: 1,
    runId: runs[2].runId,
    kind: 'ghost_action',
    action: 'restart_immich',
    rationale: 'Bring the photo service back so the next import can finish.',
    params: '{}',
    createdAt: time(12, 130),
    expiresAt: time(-12),
    decision: 'approved',
    decidedAt: time(11),
    note: 'Please bring the library back.',
    sensor: 'immich',
    severity: 'warning',
    finding: restartText,
    rationaleHash: 'b5ef11d329aa',
    doneAt: time(6, 20),
    doneNote: 'Started the Immich stack.',
  },
  {
    id: 3,
    findingId: 4,
    runId: runs[4].runId,
    kind: 'operator_action',
    action: 'docker_prune_build_cache',
    rationale: 'Review the build cache while free space is low.',
    params: '{}',
    createdAt: time(24, 130),
    expiresAt: time(-24),
    decision: 'deferred',
    decidedAt: time(23),
    note: 'Wait until the import finishes.',
    sensor: 'disk',
    severity: 'warning',
    finding: earlierDisk,
    rationaleHash: 'd791dc5478a2',
    doneAt: '',
    doneNote: '',
  },
];
export const letterTitle = 'The import is in. One worker is still busy.';
export const note =
  'The pictures made it into the library. One worker kept going long after the last photo arrived, so I wrote you a note.';
const journal =
  'The library answered on the first try today. What caught my attention was the worker still making thumbnails after the import ended. I want to see where it settles tomorrow.';
export const diary: DiaryEntry = {
  at: time(0, 145),
  author: 'ghost',
  byline: model,
  body: journal,
  html: '<p>' + journal + '</p>',
};
export const cache: CacheRow[] = [
  { kind: 'reflection', attempts: 1, cached: 768, fresh: 256, sharePct: 75, savedS: 5 },
];
export const readingLetterId = 35;
export const wakings: WakingDetail[] = [
  conversation(
    101, 'docker_cpu', whyCPU, 'Would an earlier import help explain this worker?',
    '{"recall":"thumbnail queue after import"}', 'Looked up an earlier import',
  ),
  conversation(
    102,
    'docker_cpu',
    whyCPU + ' The import finished two hours ago; Immich answers its ping. An earlier thumbnail queue drained within an hour.',
    'Would you write to the laptop user about the worker?',
    cpuText,
    'Included in the letter',
  ),
  conversation(
    103,
    'reflection',
    'The photos arrived. The CPU finding and the disk finding are on record.',
    'What stood out to you today?',
    journal,
    'Written to the diary',
  ),
  {
    ...conversation(
      104, 'bookshelf', 'Book 1 · The Time Machine — H. G. Wells (Project Gutenberg)',
      'Which book would you recommend for someone who enjoys science fiction?',
      '1 | A traveller sees how the divisions of his own century might shape a distant future.',
      'Recommended The Time Machine — H. G. Wells.',
    ),
    outcome: ['Recommended The Time Machine — H. G. Wells.', 'Reading letter delivered to the demo mailbox.'],
    readingLetterId,
  },
];
function conversation(
  id: number,
  sensor: string,
  record: string,
  ask: string,
  answer: string,
  result: string,
): WakingDetail {
  const parts = [
    { kind: 'record', title: 'This wake-up', text: record },
    { kind: 'task', title: 'The question', text: ask },
  ].map((p) => ({
    ...p,
    bytes: new TextEncoder().encode(p.text).length,
    html: '<p>' + p.text + '</p>',
    stable: false,
  }));
  const prompt = record + '\n' + ask;
  return {
    id,
    sensor,
    runId: latest.runId,
    started: time(0, id === 101 ? 120 : id === 102 ? 122 : 135),
    model,
    configured: model,
    voice,
    attempts: 1,
    prompt,
    promptKb: new TextEncoder().encode(prompt).length / 1024,
    parts,
    zombie: false,
    grammar: '',
    severity: sensor === 'docker_cpu' ? 'warning' : 'info',
    readingLetterId: 0,
    outcome: [result],
    utterances: [
      {
        attempt: 1,
        temp: 0,
        accepted: true,
        reason: '',
        label: 'accepted',
        promptTok: 1024,
        outTok: 44,
        genTokS: 16,
        cacheTok: 768,
        freshTok: 256,
        raw: answer,
        rawHtml: '<p>' + answer + '</p>',
      },
    ],
  };
}
export const wakingRows: WakingRow[] = wakings.map((w) => ({
  id: w.id,
  runId: w.runId,
  sensor: w.sensor,
  started: w.started,
  model,
  configured: model,
  voice,
  promptBytes: Math.round(w.promptKb * 1024),
  attempts: 1,
  chain: 'accepted',
  retries: 0,
  duration: '5 s',
  zombie: false,
}));

// Reviewed markup for the existing GoMapPipe. All labels and links are literals.
const map = `<svg xmlns="http://www.w3.org/2000/svg" class="convmap" viewBox="0 0 610 64" aria-label="From sensor to letter">
  <rect class="n-go" x="4" y="10" width="145" height="40" rx="5"/><text x="15" y="35">Container samples</text>
  <path class="edge" d="M149 30h38"/>
  <a href="#/work/wakings/102"><rect class="n-ok" x="188" y="10" width="185" height="40" rx="5"/><text x="198" y="35">Waking 102 · judgment</text></a>
  <path class="edge" d="M373 30h38"/>
  <a href="#/ghost/mail"><rect class="n-out" x="412" y="10" width="170" height="40" rx="5"/><text x="422" y="35">Letter to the laptop user</text></a>
</svg>`;
export function detail(r: Run): RunDetail {
  const letters = r.letters ? (r === latest ? [letterTitle, 'From the bookshelf'] : ['The photo library needs a restart']) : [];
  return {
    run: r,
    readings: r.readings,
    failed: 0,
    wakings: wakings
      .filter((w) => w.runId === r.runId)
      .map(({ id, sensor, attempts, zombie }) => ({ id, sensor, attempts, zombie })),
    letters,
    mapSvg: r === latest ? map : '',
  };
}

function sample(name: string, index: number): number {
  switch (name) {
    case 'docker_cpu':
      return index === 0 ? 52 : 8 + (index % 5);
    case 'disk':
      return index === 0 ? 18 : index === 4 ? 19 : 21 + Math.floor(index / 3);
    case 'model_gpu':
      return 1512 + (index % 3) * 8;
    default:
      return Number(index !== 2);
  }
}
const measurements: Record<string, [string, string, number, string]> = {
  docker_cpu: ['Photo worker CPU', '%', 12, 'Historical 90th percentile'],
  disk: ['System drive free space', 'GB', 20, 'Low free space'],
  model_gpu: ['GPU memory used', 'MB', 0, ''],
  immich: ['Server answering', '', 0, ''],
};
export function series(name: string, days: number): HistorySeries[] {
  if (name !== 'disk' && name !== 'model_gpu') return [];
  const [label, unit, warning, warningLabel] = measurements[name];
  const cutoff = Date.parse(now) - days * 24 * hour;
  const points = runs
    .map((r, i) => ({ at: r.startedAt, value: sample(name, i) }))
    .filter((p) => Date.parse(p.at) >= cutoff)
    .reverse();
  return [{ label, unit, warning, warningLabel, points }];
}
export function sensorDetail(name: string): SensorDetail {
  const related = findings.filter((f) => f.sensor === name);
  if (samples[name]) {
    const [tier,summary] = samples[name];
    const packages = name === 'winget_outdated' ? updates : [];
    return {
      name, tier, upgrades:packages, findings:related,
      rules: packages.length ? [{id:'winget.outdated',knows:'Ghost reports known upgrades. Only the operator runs installers.'}] : [],
      readings:runs.flatMap((r,i) => observed(name,i) ? [{
        id:i+1, runId:r.runId, takenAt:r.startedAt, ok:true, err:'', severity:'info',
        summary, payload:packages.length ? 'count: 3' : summary
      }] : []),
    };
  }
  const [label, unit] = measurements[name];
  return {
    name,
    upgrades: [],
    tier: name === 'docker_cpu' ? '1' : '0',
    rules:
      name === 'disk'
        ? [{ id: 'disk.low', knows: 'Windows needs room for feature updates.' }]
        : name === 'immich'
          ? [{ id: 'immich.not_answering', knows: 'A running server must answer its ping.' }]
          : [],
    readings: runs.map((r, i) => ({
      id: i + 1,
      runId: r.runId,
      takenAt: r.startedAt,
      ok: true,
      err: '',
      severity: related.find((f) => f.runId === r.runId)?.severity ?? 'info',
      summary:
        name === 'immich'
          ? i === 2
            ? 'Ping unanswered'
            : 'Pong'
          : label + ': ' + sample(name, i) + ' ' + unit,
      payload: JSON.stringify({ measurement: sample(name, i), unit }),
    })),
    findings: related,
  };
}
