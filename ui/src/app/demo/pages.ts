import type { read } from '../api/api';
import workflows from '../../../../src/internal/runbook/workflows.json';
import {
  cache,
  diary,
  evidence,
  findings,
  latest,
  letterTitle,
  model,
  note,
  now,
  proposals,
  runs,
  observed, sensors,
  series,
  shell,
  voice,
  wakingRows,
} from './story';

type StaticRead = Exclude<
  keyof typeof read,
  'recordedChats' | 'chatThread' | 'run' | 'runs' | 'waking' | 'findings' | 'approvals' | 'sensor' | 'history'
>;
type Responses = { [K in StaticRead]: NonNullable<ReturnType<ReturnType<(typeof read)[K]>['value']>> };
const health = sensors.map((sensor) => ({
  sensor,
  readings: runs.filter((_,i) => observed(sensor,i)).length,
  failures: 0,
  lastSeen: runs.find((_,i) => observed(sensor,i))!.startedAt,
  lastOk: true,
}));
const charter =
  'I live in this laptop. I keep watch while you are away. When I write, I tell you what I saw and what I still wonder about.';
const body = note + ' ' + findings[0].body;
const completed = proposals[1];
const readingText = 'The Time Machine — H. G. Wells\nA traveller sees how the divisions of his own century might shape a distant future.\nProject Gutenberg · https://www.gutenberg.org/ebooks/35';

export const pages = {
  runbooks: workflows.map(workflow => ({workflow, unavailable: ''})),
  settings: [
    { id: 'desktop', enabled: true, unavailable: '' },
    { id: 'downloads', enabled: true, unavailable: '' },
    { id: 'photos', enabled: true, unavailable: '' },
    { id: 'hosted_sorting', enabled: false, unavailable: '' },
  ],
  shell,
  chat: {
    resident: 'granite-4.1', profiles: [
      {id:'granite-4.1',name:'Granite 4.1 3B',rate:16.9},{id:'minicpm5',name:'MiniCPM5-2B',rate:36.5},
      {id:'qwen3',name:'Qwen3-1.7B',rate:35.9},{id:'granite-4.2',name:'Granite 4.2 3B',rate:6.1}],
    threads:[{id:'reading',title:'A reading journal',updated:Date.parse(now),status:'complete',unread:false}],
  },
  chatNotice:{unread:0},
  overview: {
    todayCounts: { runs: 3, readings: runs.slice(0,3).reduce((n,r)=>n+r.readings,0), findings: 3, letters: 3 },
    activity: [
      { job: 'storage', activity: 'findings', count: 2 },
      { job: 'services', activity: 'findings', count: 2 },
      { job: 'services', activity: 'repairs verified', count: 1 },
      { job: 'downloads', activity: 'filed', count: 1 },
      { job: 'ideas', activity: 'suggestions', count: 1 },
      { job: 'correspondence', activity: 'notes', count: 1 },
      { job: 'correspondence', activity: 'letters', count: 3 },
    ],
    runs: runs.length,
    readings: runs.reduce((n,r)=>n+r.readings,0),
    findingsTotal: findings.length,
    letters: 3,
    profile: 'lenovo',
    plan: [
      { job: 'sensor/disk', state: 'done', reason: 'observed' },
      { job: 'sensor/startup_items', state: 'deferred', reason: 'already observed today' },
      { job: 'reflection', state: 'done', reason: 'Ghost entry' },
    ],
    lastRunAgoH: 0.1,
    stale: false,
    everyHours: 6,
    recentRuns: runs.slice(0, 5),
    pending: [proposals[0]],
    findings,
    failing: [],
    note: { body: note, model, voice, writtenAt: diary.at, runId: latest.runId },
    did: [
      {
        when: completed.doneAt,
        what: 'Brought the photo library back up',
        undo: '',
        link: '/docker',
        outcome: 'worked',
        evidence,
      },
    ],
    needsYou: [proposals[0]],
    news: findings.slice(0, 2),
    diary,
    canaryUrl: '',
  },
  sensors: { sensors: health },
  wakings: { wakings: wakingRows, stats: { accepted: wakingRows.length }, runCount: runs.length, cache },
  self: {
    missing: false,
    path: 'buddha_nature.md',
    text: charter,
    html: '<p>' + charter + '</p>',
    bytes: charter.length,
  },
  diary: {
    path: 'days.md',
    entries: [
      diary,
      {
        at: runs[1].endedAt,
        author: 'go',
        byline: 'Go record',
        body: evidence,
        html: '<p>' + evidence + '</p>',
      },
    ],
  },
  mail: {
    dir: 'mail',
    letters: [
      {
        file: 'letter-03', folder: 'cur', subject: 'From the bookshelf',
        date: latest.endedAt, body: readingText, html: '<p>' + readingText + '</p>',
      },
      {
        file: 'letter-02',
        folder: 'cur',
        subject: letterTitle,
        date: latest.endedAt,
        body,
        html: '<p>' + body + '</p>',
      },
      {
        file: 'letter-01',
        folder: 'cur',
        subject: 'The photo library needs a restart',
        date: runs[2].endedAt,
        body: findings[2].body,
        html: '<p>' + findings[2].body + '</p>',
      },
    ],
    replies: [
      {
        received: completed.decidedAt,
        from: 'reader@example.invalid',
        subject: 'Re: The photo library needs a restart',
        body: completed.note,
        accepted: true,
        why: 'From the laptop user',
      },
    ],
  },
  memory: {
    person: 'Alex', born: runs[2].startedAt, waiting: 'see the violet bloom',
    moments: [
      {id:5,day:'2026-04-18',kind:'bloom',about:'poppy',text:'the poppy bloomed'},
      {id:4,day:'2026-04-17',kind:'hope',about:'bloom:violet',text:'see the violet bloom'},
      {id:3,day:'2026-04-17',kind:'wrong',about:'guesses',text:'you found out about a guess. You had guessed there would be more memory in use than 41 percent. It turned out to be 38 percent, so you were wrong'},
      {id:2,day:'2026-04-16',kind:'like',about:'poppy',text:'the poppy is what you like best here'},
      {id:1,day:'2026-04-16',kind:'water',about:'poppy',text:'you watered the poppy'},
    ],
    requests: [{wakingId:101, runId:latest.runId, sensor:'docker_cpu', when:wakingRows[0].started, action:'recall', value:'thumbnail queue after import'}],
    messages: [
      {source:'user', sender:'Alex', body:'I am importing the photo archive today.', arrived:latest.startedAt, expires:'2026-04-19T12:00:00Z', runId:''},
      {source:'go', sender:'Go · repair check', body:evidence, arrived:completed.doneAt, expires:'2026-04-19T06:00:20Z', runId:completed.runId},
    ],
    memories: [
      { runId:completed.runId, when: completed.decidedAt, kind: 'decision', what: 'Approved the Immich restart.', who: 'Alex' },
      {
        runId:proposals[2].runId, when: proposals[2].decidedAt,
        kind: 'decision',
        what: 'Deferred the cache cleanup during import.',
        who: 'Alex',
      },
    ],
    counts: { decisions: 2 },
    notes: [
      {
        id: 5, job:'services',
        writtenAt: diary.at,
        writtenBy: model,
        wakingId: 103,
        body: 'Look at the thumbnail worker after the queue drains.',
        shown: 0,
        putAwayAt: '',
        why: '',
      },
    ],
  },
  suggestions: [
    {
      id: 1,
      kind: 'model',
      ref: 'photo-queue',
      text: 'Compare tomorrow’s thumbnail queue with today’s import before changing the CPU alert.',
      model,
      suggestedAt: diary.at,
      declined: false,
    },
  ],
  tasks: {
    read: true,
    readOk: true,
    readErr: '',
    takenAt: now,
    critical: [],
    warning: [],
    tasks: ['Ghost', 'Ghost admin site', 'Ghost model server', 'Ghost canary site'].map((name, i) => ({
      name,
      registered: true,
      status: i === 0 ? 'Ready' : 'Running',
      lastRun: latest.startedAt,
      lastResult: '0',
      nextRun: i === 0 ? '2026-04-18T18:00:00Z' : 'At logon',
      verdict: 'ok',
    })),
    logs: [{ name: 'ghost.log', exists: true, mb: 0.3 }],
    dbMb: 8,
    walMb: 0.1,
    dbCheck: 'ok',
    everyHours: 6,
    lastScheduledAgoH: 0.1,
    lastScheduledStatus: 'ok',
    url: 'Simulated local site',
    tls: false,
    certNames: '',
    certDays: 0,
    sameUser: true,
    postOffice: 'Local delivery ready',
  },
  picker: {
    machine: 'Demo laptop', resident: 'granite', unavailable: '',
    choices: [
      { id:'granite', name:'Granite 4.1 3B', machine:'demo', tuning:'Vulkan · 5120 context · Q8 KV', recommended:true, installed:true,
        note:'Daily use', score:18, rate:16.9, trials:1, bee:0, pairs:0, peak:0 },
      { id:'mini', name:'MiniCPM5 2B', machine:'demo', tuning:'Vulkan · 8192 context', recommended:false, installed:true,
        note:'Longer history', score:18, rate:36.5, trials:1, bee:0, pairs:0, peak:0 },
    ],
  },
  caretaker: {
    available:true, ready:false, hired:false, model:'openai/gpt-6-luna', yearly:5, spent:0.00305,
    charter:'# The caretaker\n\nYou have come to look in on a small household that lives inside an old laptop.\n\n# Who you are\n\nYou are called Luna here. The first model to hold this job brought the name, and it stayed with the job.', room:60,
    memories:[
      {id:1,about:'person',body:'Dislikes being told the same thing twice. Said so in a reply.',by:'openai/gpt-6-luna',runId:latest.runId,at:runs[1].startedAt,putAwayAt:'',putAwayBy:''},
      {id:2,about:'house',body:'C: fills up from the package cache, never from documents.',by:'openai/gpt-6-luna',runId:latest.runId,at:runs[1].startedAt,putAwayAt:'',putAwayBy:''},
      {id:3,about:'self',body:'I write better letters when I read the last three first.',by:'openai/gpt-6-luna',runId:latest.runId,at:now,putAwayAt:'',putAwayBy:''},
      {id:4,about:'house',body:'The photo import runs until Friday.',by:'you',runId:'',at:runs[2].startedAt,putAwayAt:now,putAwayBy:'openai/gpt-6-luna'},
    ],
    visits:[
      {id:2,runId:latest.runId,at:now,model:'openai/gpt-6-luna',facts:148,letter:'',claims:[],offers:[],
        notebook:'Free space held steady after the cache was cleared, as expected. The ghost guessed right twice this week. Nothing needs a letter.',watch:['free space on C:'],forGhost:'The poppy opened while you were asleep.',saw:[],dropped:[]},
      {id:1,runId:latest.runId,at:runs[1].startedAt,model:'openai/gpt-6-luna',facts:151,
        letter:'C: lost 18.2 GB since Monday, nearly all of it in the package cache. At this rate it is full in three weeks. Clearing that one folder buys the space back.',
        claims:[{says:'C: is losing space quickly.',facts:['C: lost 18.2 GB of free space, from 92.0 GB to 73.8 GB.']}],offers:[],
        notebook:'Wrote about C:. Expect about 90 GB free if the cache is cleared.',watch:['free space on C:'],forGhost:'',saw:['disk_growth/warning/disk.filling'],dropped:[]},
    ],
  },
  hive: {
    hired:false, small:true, weights:3.4, local:shell.loaded,
    jobs:[
      {name:'Reading gauges, moving files, making repairs',who:'Go',model:'',sends:'',why:'Nothing a model writes is ever run.'},
      {name:'Deciding what matters, and writing to you',who:'A zombie',model:shell.loaded,sends:'',why:'Go’s rules come first. A zombie reads what they can’t settle.'},
      {name:'The diary, the garden and the guessing game',who:'Ghost',model:shell.loaded,sends:'',why:'This is its life. It isn’t given away.'},
      {name:'Recommending books',who:'A bee',model:shell.loaded,sends:'',why:''},
      {name:'Sorting pictures',who:'A bee',model:'SmolVLM2 500M, then '+shell.loaded,sends:'',why:'One describes the picture and the other files the description. It’s often wrong. Pictures never leave this computer.'},
    ],
    bees:[
      {kind:'curate_downloads',name:'Downloads filer',does:'Looks at loose files in Downloads and suggests a folder. Go makes the moves you approved.',now:'A bee · '+shell.loaded,wakings:9,tries:11,refused:3,lost:1,lastAt:latest.startedAt,lastId:101,lastBy:shell.loaded},
      {kind:'bookshelf',name:'Book picker',does:'Reads a short list of new books once a week and picks any you might enjoy.',now:'A bee · '+shell.loaded,wakings:3,tries:4,refused:1,lost:0,lastAt:latest.startedAt,lastId:104,lastBy:shell.loaded},
    ],
    zombies:[
      {kind:'docker_cpu',name:'docker cpu',does:'',now:'A zombie · '+shell.loaded+', when the rules can’t settle it',wakings:6,tries:9,refused:4,lost:1,lastAt:latest.startedAt,lastId:101,lastBy:shell.loaded},
    ],
    recent: wakingRows.filter(w => w.sensor !== 'reflection'),
  },
  hosted: {
    ready:false, read:'2026-12-22',
    expenses:{calls:21,unknown:1,input:22600,output:1560,total:0.00305,month:0.00231,help:1,year:0.00305,cap:5},
    assistance:{model:'openai/gpt-6-luna',mode:'local',status:'Off',usage:{attempts:0,decisions:0,unpriced:0,cost:0,usedToday:false}},
    models:[
      {about:{short:'luna',id:'openai/gpt-6-luna',name:'GPT-6 Luna',maker:'OpenAI',role:'The caretaker, and the skilled jobs a small local model can’t do.',context:1050000,in:0.1,out:0.5,note:''},inUse:false,
        uses:[{model:'openai/gpt-6-luna',purpose:'caretaker',calls:2,failed:0,input:22100,output:1500,cost:0.00296,lastAt:now}]},
      {about:{short:'haiku',id:'anthropic/claude-haiku-5.5',name:'Claude Haiku 5.5',maker:'Anthropic',role:'The other model that can run the whole ghost.',context:1000000,in:0.1,out:0.5,note:''},inUse:false,uses:[]},
    ],
  },
  changes: {
    days:7, from:runs[runs.length-1].startedAt, to:now,
    watched:['disk','disk_usage','uptime','docker_state','startup_items','winget_outdated'],
    changes:[
      {sensor:'disk',kind:'shrank',text:'C: lost 18.2 GB of free space, from 92.0 GB to 73.8 GB.',from:runs[runs.length-1].startedAt,to:now},
      {sensor:'startup_items',kind:'added',text:'Now starts with Windows: Fictional Sync (current user).',from:runs[runs.length-1].startedAt,to:now},
      {sensor:'winget_outdated',kind:'changed',text:'Sample Editor went from 4.1 to 4.2.',from:runs[runs.length-1].startedAt,to:now},
    ],
  },
  garden: {
    enabled:true, pin:'You have visited your garden three times and collected one nature card. Yesterday you watered the poppy.',
    state: {
      slips:[{id:'leaf-1',topic:'wind',text:'Seeds can travel by wind.',day:'2026-04-15'}],
      pots:[{name:'poppy',stage:1,sun:true,water:1},{name:'violet',stage:0,sun:true,water:1},{name:'daisy',stage:1,sun:true,water:0}],
      visits:[
        {day:'2026-04-15',action:'read',weather:'',receipt:'Seeds can travel by wind.'},
        {day:'2026-04-16',action:'pass',weather:'',receipt:'Rested.'},
        {day:'2026-04-17',action:'water poppy',weather:'snow',receipt:'poppy watered. It had snowed, because the computer restarted.'}
      ],
      count:3, page:1, puzzle:false, gift:false, boot:''
    },
    record:'4 right of 7. Always giving the luckier single answer would have scored 5.',
    guesses:[
      {askedAt:'2026-04-17T09:00:00Z',id:8,day:'2026-04-17',metric:'memory_used',label:'memory in use',unit:'percent',was:41,options:'less,more',choice:'more',model:shell.loaded,became:0,settledDay:'',outcome:''},
      {askedAt:'2026-04-16T09:00:00Z',id:7,day:'2026-04-16',metric:'disk_free',label:'free space on the main disk',unit:'GB',was:75.1,options:'more,less',choice:'less',model:shell.loaded,became:73.8,settledDay:'2026-04-17',outcome:'right'},
    ]
  },
  backups: {
    contents:{files:1,versions:1,lastFiles:now,bytes:3162112,partial:false},remembered:false,manual:{finished:'',running:false,message:'',copied:0,remaining:0,limited:false,failed:false},keyPath:'',destinations:[{lastSeen:now,lastDrill:'',id:'sample',name:'Desk',protection:'readable',priority:'all',automatic:true,lastCheck:now,connected:true,result:'unchanged',problem:''}],
    password:false,highOnly:false,reserve:16,encrypted:false, coverage:{revision:'sample',nextBytes:0,skipped:0,skippedBytes:0,excludeArchives:true,scanned:now,problem:'',limited:false,groups:[
      {policy:'',priority:'normal',id:'sample-photos',folder:'Pictures',kind:'Images',count:1,saved:1,bytes:3145728,oversize:0,choice:'include',advice:'protect',
       items:[{modified:0,priority:'inherit',reason:'',proposed:false,copies:1,id:'sample-image',name:'Summer garden.jpg',bytes:3145728,saved:true,choice:''}]},
      {policy:'',priority:'normal',id:'sample-records',folder:'Downloads',kind:'Documents',count:1,saved:0,bytes:524288,oversize:0,choice:'review',advice:'ask',
       items:[{modified:0,priority:'inherit',reason:'',proposed:false,copies:0,id:'sample-document',name:'Orchard plan.pdf',bytes:524288,saved:false,choice:''}]}
    ]}, volumes:[], enrolled:true, connected:true, drive:'USB', freeMiB:420, repository:'sample', automatic:true,
    lastCheck:now, result:'unchanged', problem:'',
    history:[{id:'sample',when:now,files:4,changed:1,memory:true,bytes:16384},
      {id:'earlier',when:runs[3].endedAt,files:3,changed:3,memory:false,bytes:12000}],
  },
  cloud: {available:true,ready:false,hired:false,mode:'local',provider:'luna',expenses:{calls:21,unknown:1,input:22600,output:1560,total:0.00305,month:0.00231,help:1,year:0.00305,cap:5}},
  harnessModel: {
    recovery: {enabled:true,attempt:latest.startedAt,outcome:'Expected model and context verified'},
    runtime: {
      profile: 'lenovo', sampled: now, checked: now, lastOk: now, lastBuild: 'b12774-171527522', build: 'b12774-171527522',
      total: 16384, available: 9200, resident: 940, peak: 1230, budget: 0, recordAt: now, recordError: false,
      record: { installed: 'b12977', configured: 'b12774', benchmark: 'b12774', release: 'v1.1.1', releaseBuild: 'b12977', published: '2026-12-04', prerelease: false, graphics: 'dedicated', budgetPercent: 0 },
      launchAt: now, backend: 'Vulkan', threads: 4, cacheType: 'q8_0 / q8_0', requested: '99', offloaded: '28/28',
    },
    shell,
    gpu: { placement: 'NVIDIA listed the process serving the model endpoint.', read: true, takenAt: now, gpu: 'GeForce GTX 1050 Ti', usedMb: 1512, totalMb: 4096, processes: 1 },
    slot: { up: true, tokens: 5120, busy: false, unknown: false },
    cache,
    warm: { file: 'reflection.slot', sizeMb: 42, savedAt: latest.endedAt },
  },
  harnessStorage: {
    stateDir: 'demo-state',
    files: [
      { name: 'ghost.db', exists: true, mb: 8, files: 1, changed: latest.endedAt },
      { name: 'days.md', exists: true, mb: 0.02, files: 1, changed: diary.at },
      { name: 'mail', exists: true, mb: 0.01, files: 2, changed: latest.endedAt },
    ],
  },
  drives: {
    drives: [
      {
        mount: 'C:',
        totalGb: 256,
        freeGb: 18,
        status: 'low',
        hasRate: true,
        medianGbPerDay: 1,
        days: 7,
        daysToFull: 18,
        dayGb: 3,
        series: series('disk', 30)[0].points,
        skipped: '',
      },
    ],
    takenAt: now,
    warnGb: 20,
    critGb: 5,
    fillDays: 30,
    jumpGb: 20,
    space: [{ mount: 'C:', at: now, report: 'Docker build cache: 6 GB reclaimable.' }],
  },
  desktop: {
    files: { enabled: true, previewOnly: false, dir: 'Desktop', loose: 5, folders: [], runs: [] },
    mode: 'review', previewsRemaining: 0, lastPreviewAt: latest.startedAt,
    lastPreview: [{from:'Desktop/map.pdf',to:'Desktop/Walks/map.pdf',undone:false}],
    preview: [{from:'Desktop/route.pdf',to:'Desktop/Walks/route.pdf',undone:false}],
  },
  downloads: {
    enabled: true, previewOnly: false,
    dir: 'Downloads',
    folders: [{ name: 'Radio club', files: 4, capped: false }],
    loose: 1,
    runs: [
      {
        runId: runs[1].runId,
        at: runs[1].endedAt,
        moved: 1,
        undone: 0,
        folders: ['Radio club'],
        undo: 'ghost tidy undo --run ' + runs[1].runId,
        moves: [{ from: 'Downloads/manual.pdf', to: 'Downloads/Radio club/manual.pdf', undone: false }],
      },
    ],
  },
  books: {
    enabled: true, genre: 'Science fiction', library: 'D:\\Documents\\Books',
    database: 'D:\\Documents\\Books\\metadata.db', libraryStatus: 'ready', count: 3,
    letterAt: latest.endedAt, letterRun: latest.runId,
    letterText: readingText,
  },
  docker: {
    desktop: {
      takenAt: now,
      appRunning: true,
      engine: 'running',
      engineErr: '',
      desktopVersion: '4.48',
      resourceSaver: false,
      clientVersion: '28',
      clientPath: 'docker.exe',
      bundledCli: 'docker.exe',
      cliShadowed: false,
      signatures: [],
      unknown: [],
    },
    containers: {
      takenAt: now,
      daemonDown: false,
      running: 4,
      stopped: 0,
      unhealthy: 0,
      hidden: 0,
      list: ['immich_server', 'immich_postgres', 'immich_redis', 'calibre-web'].map((name) => ({
        name,
        state: 'running',
        health: 'healthy',
        status: 'Up 6 hours',
      })),
    },
    immich: {
      configured: true,
      takenAt: now,
      up: 3,
      answering: true,
      version: 'v3.4.2',
      latest: 'v3.4.2',
      exposed: false,
      dockerDown: false,
    },
    calibre: { configured:true, takenAt:now, up:1, answering:true, version:'0.6.26', latest:'0.6.26', exposed:false, dockerDown:false },
    disk: { takenAt: now, daemonDown: false, imagesGb: 3, volumesGb: 8, buildCacheGb: 6 },
    actions: [
      {
        at: completed.doneAt,
        action: completed.action,
        summary: completed.doneNote,
        state: 'approved',
        note: completed.note,
        findingBody: completed.finding,
        outcome: 'worked',
        evidence,
      },
    ],
  },
} satisfies Responses;
