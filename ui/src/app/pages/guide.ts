import { Component, computed, input } from '@angular/core';

const topics = {
  sensors: [
    'A sensor measures one part of the computer. Its tier tells you how often Ghost checks it. Open a reading to see the measurements or the error that prevented the check.',
    'Some sensors have rules for familiar problems, such as a drive running low on space. When a reading needs a closer look and a rule can’t settle it, Ghost can ask the local model to review the evidence. A reading can be useful even if it produces no finding.',
  ],
  findings: [
    'A finding is something Ghost noticed. The model label links to the conversation and shows the temperature used to generate the text. A Go label means a rule supplied the explanation. The app calculates severity and counts in both cases.',
    'Your feedback tells Ghost which findings were worth bringing to your attention. The signal report uses those ratings to measure how often alerts were useful.',
  ],
  runs: [
    'A run groups the checks and conversations from one pass through a workflow. Open a conversation on the map to read it. Some runs finish entirely with rules.',
    'Replay means Ghost used a prepared set of readings. Check a scheduled run for the current state of the machine. Partial means a step could not finish. Check the run note for details.',
  ],
  wakings: [
    'A waking is one conversation with the model. Open a reflection to see what Ghost knew when it wrote its diary. A zombie reviews one task without the diary.',
    'The prompt shows the context the model received. Choose Exact text to see it as the model did. A grammar limits the forms a reply can take. If a reply fails validation, Ghost can try again. Each attempt shows the reply and the check it passed or failed.',
    'The weekly summary counts outcomes and shows how much text the server reused from its prompt cache. Time saved is an estimate based on how fast this machine reads fresh text for that kind of waking.',
  ],
  diary: [
    'Ghost writes one page a day about something that happened to it. Bold entries with a coloured line are reflections. The byline names the model when known. Older entries may simply say Ghost.',
    'A grey entry is an automatic record made when reflection was off or unavailable. Open Wakings to read the conversations behind the entries, and to see whether a page was rejected, including for repeating an earlier one.',
    'After time away, Ghost adds an automatic record for each missed date from its readings and the power history. Those days are never written up afterwards. When the records cannot establish what happened, the diary says so.',
  ],
  memory: [
    'What happened to Ghost is a list of plain facts: what it did in the garden, what the caretaker told it, what it is looking forward to and what it likes. Go picks the few that belong with today and shows them before Ghost writes. Ghost never sees its own old pages, because it copies them.',
    'Pin a short message to give Ghost context for the next 24 hours. A memory can last longer. Follow its source link to see why Ghost kept it.',
    'Memory requests show when Ghost asked to look something up, save a note or put one away. Feedback and decisions record your responses.',
  ],
  garden: [
    'Ghost can visit its garden once a day after a scheduled run, whatever else is going on. It can tend a flower, collect or look up a nature card, try a puzzle, give you a sketch or rest. Plants keep their progress between visits.',
    'Ghost sees the rules and each pot’s light, water and growth stage. It decides how to play. The garden pin reminds Ghost about past visits. Cards stay in the collection across seasons. The first three are about plants. Later cards come from a 2019 snapshot of US national park inventories.',
    'The computer’s body makes the weather. A restart brings snow, and nothing grows or dries that day. If the graphics card ran hotter than its usual peak, the soil dries out before Ghost arrives.',
    'The two replays show Granite 4.1 3B playing eight visits each. In the first trial it saw all moves and the last result. In the second it saw which moves could help each flower and the last three results. Granite still chose the move. Replays leave your garden unchanged.',
  ],
  hive: [
    'A bee is called for one errand, such as choosing a book or filing a download. A zombie looks at one gauge and says one thing. Neither has a diary or remembers the last time. They are the same small model Ghost runs on, woken without a self.',
    'Refused counts the answers Go didn’t accept, because they echoed the prompt, broke the format or made no sense. Came to nothing means every attempt was refused.',
    'When you hire a caretaker and the local model has fewer than 8 billion parameters, the caretaker takes over the errands that need judgment. The table shows who does each one now.',
  ],
  hosted: [
    'These are the OpenRouter models Ghost knows how to call. In use means your present settings can call it. The counts and costs come from this computer’s own record. OpenRouter’s bill is the final word.',
    'Every call asks OpenRouter for a provider that doesn’t keep or train on the data, and refuses a higher price than the one shown.',
  ],
  caretaker: [
    'The caretaker is a hosted model that visits about once a day and sooner when something new goes wrong. It reads everything Ghost has recorded, decides whether you need a letter, and writes in its notebook for the next visit. It can ask for a repair. You approve it.',
    'Nobody holds the job until you hire them. The yearly budget covers every hosted call from this computer. Go checks it before each request and stops when it is spent. Run ghost caretaker case to read exactly what would be sent.',
    'A notebook page is about one visit, and only recent pages are read again. A memory is read at the start of every visit until someone puts it away. You can add one, or put one away. The charter says what the job is and who holds it. If the model changes, the name, the charter and the memories stay.',
    'Critical findings are mailed by Go even if the caretaker is away or says nothing.',
  ],
  cases: [
    'A case is a help desk ticket about this computer. Go opens one for each warning, keeps it up to date, and marks it fixed when it measures that the trouble is gone. The ghost and the caretaker can open one too.',
    'If this computer has joined a hub, its cases go to an agent outside the house, which can look into them and talk to you. What it answers is text. The caretaker reads it, and nothing in it is run.',
    'While the agent keeps reading, a warning rests in its case and is not mailed. If the agent hasn’t looked for three days, or the hub can’t be reached, warnings are mailed again. Critical findings are always mailed.',
  ],
  'pen-pal': [
    'The ghost has a pen pal: the agent at the hub. Once a day, when something has happened to it, it is asked whether it feels like writing. Letters are not work and never become cases.',
  ],
  changes: [
    'This compares two moments Ghost recorded: disk space, folders, installed apps, startup items, containers, updates and restarts. No model is involved. A change is dated by the readings on either side of it, so it happened somewhere in between.',
  ],
  backups: [
    'Identity snapshots keep Ghost’s charter, diary, available digests, garden history, collected cards and open notes. Ghost keeps previous versions on the drive.',
    'For household files, Ghost checks names, dates and sizes up to two folders deep in Desktop, Pictures and Documents, plus loose files in Downloads. It skips installers, disk images and generic archives. Ghost reviews group totals during scheduled runs. You choose what gets copied.',
  ],
  models: [
    'Ghost Bench measures performance on Ghost’s work. Bee Bench tests smaller tasks and records decisions, pairs and peak server memory. Scores and speeds reflect the settings and software used during each test. The picker shows the current launch recommendation for each model.',
  ],
  tasks: [
    'Windows runs Ghost’s scheduled checks while you are signed in, with your normal permissions. The admin site starts at sign-in. Windows checks every five minutes and restarts it if needed. The canary site shows a separate test history.',
    'The Lenovo profile starts the model server at sign-in. Other profiles can manage it separately. Use ghost schedule status to inspect tasks and ghost schedule xml to review their definitions before installing or removing them.',
  ],
};

export type Topic = keyof typeof topics;
const keys = Object.keys(topics) as Topic[];

@Component({
  selector: 'g-guide',
  template: `
    <h1>Page guide</h1>
    @for (key of ordered(); track key) {
      <section class="section-panel">
        <h2>{{key}}</h2>
        @for (paragraph of topics[key]; track paragraph) {<p>{{paragraph}}</p>}
      </section>
    }
  `,
  styles: `section {margin-block:.7rem} h2::first-letter {text-transform:uppercase}
    p {max-width:72ch;line-height:1.55}`,
})
export class GuidePage {
  topic = input<string>();
  protected topics = topics;
  protected ordered = computed(() => keys.slice().sort((a,b) =>
    Number(b === this.topic()) - Number(a === this.topic())));
}
