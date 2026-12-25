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
    'The prompt shows the context the model received. Expand a section to inspect it. A grammar limits the forms a reply can take. If a reply fails validation, Ghost can try again. Each attempt shows the reply and the check it passed or failed.',
    'The weekly summary counts outcomes and shows how much text the server reused from its prompt cache. Time saved is an estimate based on how fast this machine reads fresh text for that kind of waking.',
  ],
  diary: [
    'Ghost writes for its next waking, even on days when it sends no mail. Bold entries with a coloured line are reflections. The byline names the model when known. Older entries may simply say Ghost.',
    'Each run can leave an entry. Check Runs to see whether it was scheduled or started by hand. A grey entry is an automatic record. Open Wakings to see whether a reflection was rejected, including for repeating an earlier entry.',
    'After time away, Ghost checks past dates in local time. It fills empty dates first, then revisits days with only automatic readings. A backfill appears at 11:59 pm on the date it describes. One reflection covers that date even if several scheduled runs were missed.',
    'A full day marked off needs shutdown and startup evidence. When the records cannot establish what happened, the diary says so.',
  ],
  memory: [
    'Pin a short message to give Ghost context for the next 24 hours. A memory can last longer. Follow its source link to see why Ghost kept it.',
    'Memory requests show when Ghost asked to look something up, save a note or put one away. Feedback and decisions record your responses.',
  ],
  garden: [
    'Ghost can visit its garden once a day after a quiet scheduled run. It can tend a flower, collect or look up a nature card, try a puzzle, give you a sketch or rest. Plants keep their progress between visits.',
    'Ghost sees the rules and each pot’s light, water and growth stage. It decides how to play. The garden pin reminds Ghost about past visits. Cards stay in the collection across seasons. The first three are about plants. Later cards come from a 2019 snapshot of US national park inventories.',
    'The two replays show Granite 4.1 3B playing eight visits each. In the first trial it saw all moves and the last result. In the second it saw which moves could help each flower and the last three results. Granite still chose the move. Replays leave your garden unchanged.',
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
      <details class="section-panel" [open]="key === topic()">
        <summary>{{key}}</summary>
        @for (paragraph of topics[key]; track paragraph) {<p>{{paragraph}}</p>}
      </details>
    }
  `,
  styles: `details {margin-block:.7rem} summary {cursor:pointer;font-weight:600}
    summary::first-letter {text-transform:uppercase} p {max-width:72ch;line-height:1.55}`,
})
export class GuidePage {
  topic = input<string>();
  protected topics = topics;
  protected ordered = computed(() => keys.slice().sort((a,b) =>
    Number(b === this.topic()) - Number(a === this.topic())));
}
