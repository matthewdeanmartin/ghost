import { Component, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { Icon } from '../design/icon';

interface Step { actor: 'Go' | 'Model' | 'You'; title: string; detail: string; }
interface Flow { name: string; steps: Step[]; next: string; path: string; link: string; }

const flows: Flow[] = [
  { name: 'A scheduled waking', steps: [
    { actor: 'Go', title: 'Read the laptop', detail: 'Windows wakes Ghost. Sensors record facts such as free space and which services answered. Rules recognize familiar faults.' },
    { actor: 'Model', title: 'Consider the unusual', detail: 'For a reading that needs judgment, a worker gets the evidence. A container using more CPU than usual might warrant a note or a quiet entry in the transcript.' },
    { actor: 'Model', title: 'Write the day', detail: 'In a separate conversation, Ghost reads its charter, recent diary, today’s facts and incoming letters. It writes a diary entry and a possible note for you.' },
    { actor: 'Go', title: 'Record and deliver', detail: 'Go saves the entry. When there is something to report, it assembles a letter. A periodic heartbeat breaks a long stretch of quiet.' },
  ], next: 'The next reflection can read this entry. A reply from you joins the evidence for a later waking.', path: '/work/runs', link: 'Explore runs' },
  { name: 'An approved file move', steps: [
    { actor: 'Go', title: 'Gather examples', detail: 'An enabled Desktop or Downloads review gathers loose filenames, available excerpts and examples from existing folders.' },
    { actor: 'Model', title: 'Suggest a home', detail: 'Ghost can group a calibration note with an experiment, suggest a new folder or leave the files loose.' },
    { actor: 'You', title: 'Review the group', detail: 'Approvals shows the filenames and destination together. You can approve, reject or defer the proposal.' },
    { actor: 'Go', title: 'Recheck and move', detail: 'On a later run, Go checks the switch, approval expiry and file contents. It moves approved files without overwriting and records the paths for undo.' },
  ], next: 'A paused approval can resume before it expires. The move history shows what actually changed.', path: '/work/approvals', link: 'Open approvals' },
  { name: 'Book recommendations', steps: [
    { actor: 'Go', title: 'Check the shelf', detail: 'Once a week, Go checks your Calibre library and earlier reading letters to see which books you already own or have heard about.' },
    { actor: 'Go', title: 'Gather candidates', detail: 'Go fetches free titles in your configured genre from publisher catalogues and gives Ghost a numbered shortlist.' },
    { actor: 'Model', title: 'Choose what to recommend', detail: 'Ghost can pick up to three titles, explain what caught its interest, or leave the shelf quiet this week.' },
    { actor: 'Go', title: 'Deliver the reading letter', detail: 'Go checks the choices, attaches the publisher links and records what was selected and whether a letter reached the mailbox.' },
  ], next: 'The next review uses the saved selection history. Books shows the letter and the waking behind it.', path: '/books', link: 'Visit Books' },
  { name: 'Pictures and Immich', steps: [
    { actor: 'Go', title: 'Import daily', detail: 'Go checks each picture or video against the Immich library by content. It uploads missing copies even when photo curation is off.' },
    { actor: 'Model', title: 'Caption when due', detail: 'In a separate weekly job, the scheduler checks for eligible pictures. With curation enabled, it can briefly switch to a vision model to describe them.' },
    { actor: 'Model', title: 'Choose a category', detail: 'Back on the text model, Ghost uses a caption to choose a filing category or keep the picture in place. It also supplies searchable tags.' },
    { actor: 'Go', title: 'File and sync', detail: 'Go checks the destination and records reversible moves. Import can publish the saved tags to the matching Immich asset while curation is on.' },
  ], next: 'The next import recognizes the same contents after a rename. Weekly curation and daily copying have independent schedules.', path: '/settings', link: 'View curation settings' },
];

@Component({
  selector: 'g-system-map',
  imports: [Icon, RouterLink],
  templateUrl: './system-map.html',
  styleUrl: './system-map.css',
})
export class SystemMapPage {
  protected readonly flows = flows;
  protected readonly selected = signal(flows[0]);
}
