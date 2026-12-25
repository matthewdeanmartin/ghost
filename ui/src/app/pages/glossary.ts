import { Component, computed, signal } from '@angular/core';

const glossary = [
  { section: 'Ghost and its memory', entries: [
    { term: "Bees (worker bees)", meaning: "A small model call given a judgment to make. A bee might read unfamiliar container log lines and decide whether they deserve a letter." },
    { term: "Byline", meaning: "The model name and generation details attached to words a model wrote. They tell you which model actually answered." },
    { term: "Caretaker", meaning: "The job of looking after Ghost and the computer. You can hire a hosted model for it. The name, charter, notebook and memories belong to the job, so they stay if the model changes." },
    { term: "Charter (self, Buddha nature)", meaning: "The document that says who Ghost is. The caretaker reads it, and the garden and conversations use its character card. The daily page is written without it. Its filename is buddha_nature.md. The caretaker has its own, caretaker.md. A worker charter is the shorter introduction used for a single job." },
    { term: "Diary (days.md)", meaning: "Ghost’s dated account of life on the laptop. It isn’t shown its old pages, because it copies them. Go reminds it of what happened instead." },
    { term: "Ghost", meaning: "The one who lives in the laptop. Its charter, diary and saved memories give it continuity when the model doing the thinking changes." },
    { term: "Go", meaning: "The programming language used for Ghost’s ordinary code. A “Go record” contains facts the program recorded directly." },
    { term: "Ledger", meaning: "The program’s record of events. Ghost can consult it to check what happened on an earlier run." },
    { term: "Moment and hope", meaning: "A moment is one thing that happened to Ghost, kept by Go. A hope is something Ghost chose to look forward to. Go tells it when the hope comes true." },
    { term: "Pin, recall and put away", meaning: "A pin keeps your message available for 24 hours. Recall looks up an earlier memory for a job. Putting a memory away retires it from active use. Its entry remains visible." },
    { term: "Reckoning and digest", meaning: "The Reckoning is Ghost’s weekly look back, made from a week that Go counted. The digest is that count, with what Ghost said it liked best." },
    { term: "Reflection", meaning: "The conversation in which Ghost reads the day’s facts alongside its own history, writes its diary entry and can add a note to a letter." },
    { term: "Voice", meaning: "A versioned set of words used to address the model. The voice on a transcript identifies which instructions that waking received." },
    { term: "Zombies", meaning: "The label on a waking that sees one task and its evidence without Ghost’s personal history. “Bee” describes the job a worker does. “Zombie” tells you what that worker knew about Ghost." },
  ] },
  { section: 'Work and observations', entries: [
    { term: "Baseline", meaning: "Earlier observations used for comparison. Heavy CPU use might be ordinary for one container and unusual for another." },
    { term: "Browsing hosts and browser novelty", meaning: "In a web address such as books.example.org/title/7, the host is books.example.org. With Firefox history enabled, Ghost compares recently visited hosts with an earlier period. A “new host” was absent in that comparison period." },
    { term: "Catalogue and lab idea", meaning: "The catalogue holds prepared suggestions with requirements and costs. A lab idea is a project a model proposes for you to consider." },
    { term: "Conversation map", meaning: "The diagram of what a model was told, what it said and what happened afterward. The width of an input segment shows how many bytes it occupied." },
    { term: "Expert rule and runbook", meaning: "An expert rule recognizes a known situation from measurements. The runbook describes available responses and who may carry them out." },
    { term: "Finding and severity", meaning: "A finding records something worth noting about a reading. Severity describes its urgency. The reading, the finding and a letter about it are separate records." },
    { term: "Fresh (quiet jobs)", meaning: "The code’s name for the question “Is there a reason to do this job now?” Each job answers differently. The catalogue suggester currently needs a newly visited website host and an eligible suggestion. Opening a new program alone won’t wake it." },
    { term: "Heartbeat", meaning: "A periodic letter that lets you know Ghost is still working after quiet days." },
    { term: "Observability", meaning: "The section for inspecting what the laptop measured, when it measured it and which findings came from those readings." },
    { term: "Perception", meaning: "The part of a run that interprets sensor readings. Ordinary rules settle familiar cases. An unresolved reading can go to a worker." },
    { term: "Process", meaning: "A running copy of a program. Seeing a process tells Ghost the program was running when sampled." },
    { term: "Quiet job and cooldown", meaning: "A quiet job uses spare time for work such as suggesting a project. A cooldown makes a job or suggestion wait before it can recur." },
    { term: "Run", meaning: "One pass through the laptop’s scheduled or manually requested work. A run can take readings and record results even if it never calls a model." },
    { term: "Sensor and reading", meaning: "A sensor checks one aspect of the laptop. Its reading is the observation at a particular time, such as how much disk space was free." },
    { term: "Tier", meaning: "A group of sensors on the same checking schedule. A manual all-tier run asks for checks that might ordinarily wait until another day." },
    { term: "Waking", meaning: "A recorded conversation for one task within a run. Open it to see the instructions, evidence, replies and outcome. A run can contain several wakings." },
  ] },
  { section: 'Models and transcripts', entries: [
    { term: "Attempt, utterance and void", meaning: "An attempt is one try at answering. Its utterance is the reply recorded in the transcript. Void means no answer text came back." },
    { term: "Cache, read fresh and warm start", meaning: "A cache saves work the model already did while reading text. “Read fresh” counts input tokens it processed again. A warm start restores saved work so the next request can begin sooner." },
    { term: "GPU, VRAM and Vulkan", meaning: "The GPU is the graphics processor that helps run the model. VRAM is its dedicated memory. Vulkan is the interface the model server uses to work with the graphics hardware." },
    { term: "Grammar (GBNF)", meaning: "A description of the answer shapes the server allows, such as a folder choice followed by tags. A reply can fit the grammar and still choose the wrong folder." },
    { term: "Harness", meaning: "The software around the model. It gathers facts, builds requests, checks answers and carries out allowed actions." },
    { term: "Prompt and system prompt", meaning: "A prompt is the text supplied to the model. The system prompt sets the instructions for the conversation." },
    { term: "LLM and vision model", meaning: "A large language model (LLM) reads and generates text. Granite handles text jobs on this laptop. A vision model can also read image pixels, which is how the weekly photo job gets its captions." },
    { term: "Repetition and transport error", meaning: "Repetition means a reply got stuck repeating words. A transport error means the request to the model server failed. A transcript records which happened." },
    { term: "Resident model, shell and weights", meaning: "The resident model is the one loaded and ready on the laptop. “In the shell” shows which model the server actually has. Weights are the model files it loads." },
    { term: "Slot", meaning: "The model server’s place for processing a request. A busy slot means the server is working on one." },
    { term: "Temperature and retry ladder", meaning: "Temperature controls variation when the model chooses its next token. The ladder lists the temperatures used on successive attempts." },
    { term: "Token, context size and max out", meaning: "A token is a small piece of text. Context size is the total space available for the request and reply. Max out caps the reply. Tok/s measures how fast the model produces tokens." },
    { term: "Validation and echo", meaning: "Validation checks whether a reply is usable for its task. An echo is a reply refused for copying supplied text where the task called for an original answer." },
  ] },
  { section: 'Files, decisions and services', entries: [
    { term: "Allowlist and hash", meaning: "An allowlist names actions the code permits. A hash is a short fingerprint of data. Approvals use a hash to detect a changed proposal, and filing uses one to detect changed file contents." },
    { term: "Approval, rationale and expiry", meaning: "A proposal asks permission for a specific action. Its rationale explains why. Approval records your decision. Ghost checks again before acting. Expiry is the last time that approval can be used." },
    { term: "Calibre-Web and reading shelf", meaning: "Calibre-Web is the service for browsing the ebook library. The reading shelf is the set of books Ghost considers for its reading recommendations." },
    { term: "Curation, pile and loose file", meaning: "Curation means organizing material for later use. In a folder review, a pile is the small set of files Ghost considers together. A loose file sits directly in the folder being reviewed." },
    { term: "Docker, container and Compose", meaning: "Docker runs services such as Immich in isolated environments called containers. A Compose file describes which services belong to a project and how to start them." },
    { term: "Immich, import and caption", meaning: "Immich is the photo library. Import copies eligible pictures and videos into it and checks for existing copies. A caption describes an image for weekly filing. Tags are searchable subject labels." },
    { term: "Loopback and endpoint", meaning: "An endpoint is an address where a service answers. A loopback address, such as 127.0.0.1, reaches a service on this laptop." },
    { term: "Post office, Maildir, POP3 and SMTP", meaning: "Ghost’s local post office connects to your mail reader. Maildir is the on-disk mailbox. Thunderbird uses POP3 to collect letters and SMTP to send replies." },
    { term: "Preview, manifest and undo", meaning: "A preview shows a proposed arrangement. A filing manifest records the exact sources and destination for approval. The move journal lets Ghost put a moved file back." },
    { term: "Production, canary and realm", meaning: "Production is the Ghost whose letters you normally read. Canary is a separate test environment with its own records and mail. Realm means which of those environments you are looking at." },
    { term: "Replica, inventory and probe", meaning: "A replica is one running instance of a service. An inventory compares the instances expected with those observed. A probe is a specific check, such as asking whether a service answers." },
    { term: "Task Scheduler and logon task", meaning: "Windows Task Scheduler starts work on a timetable or event. A logon task starts when you sign in, such as the task that brings up the admin site." },
  ] },
];

@Component({
  selector: 'g-glossary',
  styles: `
    :host { display: block; max-width: 76ch; }
    label, dt { display: block; font-weight: bold; }
    input { margin-block: .4rem 1rem; width: min(100%, 32rem); }
    dd { margin: .2rem 0 1rem; }
  `,
  template: `
    <h1>Glossary</h1>
    <label for="term">Find a term or phrase</label>
    <input #term id="term" type="search" (input)="query.set(term.value)" />
    @for (group of matches(); track group.section) {
      <section>
        <h2>{{ group.section }}</h2>
        <dl>
          @for (entry of group.entries; track entry.term) {
            <dt>{{ entry.term }}</dt>
            <dd>{{ entry.meaning }}</dd>
          }
        </dl>
      </section>
    } @empty { <p role="status">No matching terms.</p> }
  `,
})
export class GlossaryPage {
  protected query = signal('');
  protected matches = computed(() => {
    const query = this.query().trim().toLowerCase();
    return glossary.map(group => ({
      section: group.section,
      entries: group.entries.filter(entry =>
        (entry.term + ' ' + entry.meaning).toLowerCase().includes(query)),
    })).filter(group => group.entries.length > 0);
  });
}
