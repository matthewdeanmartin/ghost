import { Component, computed, signal } from '@angular/core';
import schema from './schema.json';

const groups = [
  ['Checks and scheduling','run','job_attempt','job_activity','availability','reading','finding','label'],
  ['Conversations and memory','waking','utterance','chat_turn','note_to_self','pinned_message','day_note','diary_presence','garden','guess','moment','ghost_life','caretaker_visit','caretaker_memory','pen_letter'],
  ['Decisions and repairs','proposal','approval','execution','action_check','idea','suggestion','suggestion_decline'],
  ['Cases','house_case','case_comment','hub_state'],
  ['Mail and files','letter','outbox','reply','book_review','bookshelf_result','file_move'],
  ['Settings','feature_flag','cloud_policy','cloud_call','caretaker_policy'],
];
const edges = schema.flatMap(t => t.Links.map(l => ({...l, source:t.Name})));

@Component({
  selector: 'g-database',
  templateUrl: './database.html',
  styleUrl: './database.css',
})
export class DatabasePage {
  protected readonly tables = schema;
  protected readonly groups = [...groups, ['Other', ...schema.map(t=>t.Name).filter(n=>!groups.some(g=>g.includes(n)))]]
    .filter(g=>g.length>1);
  protected readonly selected = signal('finding');
  protected readonly table = computed(()=>schema.find(t=>t.Name===this.selected())!);
  protected readonly incoming = computed(()=>edges.filter(e=>e.Target===this.selected()));
  protected readonly outgoing = computed(()=>edges.filter(e=>e.source===this.selected()));
  protected readonly keyColumns = computed(()=>new Set([...this.incoming().map(e=>e.To), ...this.outgoing().map(e=>e.From)]));
  protected readonly links = computed(()=>edges.filter(e=>e.source===this.selected() || e.Target===this.selected()));
}
