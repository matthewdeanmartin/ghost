import { Info } from '../shared/info';
import { Component, computed, inject, signal } from '@angular/core';
import { firstValueFrom } from 'rxjs';
import { errorText, read, Writes } from '../api/api';
import { READ_ONLY } from '../api/read-only';
import { Err } from '../shared/parts';
import guided from './garden-guided.json';
import play from './garden-play.json';

@Component({
  selector: 'g-garden',
  imports: [Info, Err],
  styleUrl: './garden.css',
  templateUrl: './garden.html',
})
export class GardenPage {
  protected readonly page = read.garden();
  protected readonly locked = inject(READ_ONLY);
  private readonly writes = inject(Writes);
  protected readonly query = signal('');
  protected readonly collection = computed(() => {
    if (this.view()==='live') return this.page.value()?.state.slips ?? [];
    const seen = new Set<string>();
    return this.trial().slice(0,this.index()+1).filter(v => {
      if (v.action !== 'read' || seen.has(v.receipt)) return false;
      seen.add(v.receipt);
      return true;
    }).map(v => ({id:v.day, day:v.day, topic:'nature', text:v.receipt}));
  });
  protected readonly results = computed(() => {
    const terms = this.query().toLowerCase().trim().split(/\s+/);
    return this.collection().filter(c => {
      const text = [c.id,c.topic,c.day,c.text].join(' ').toLowerCase();
      return terms.every(word => text.includes(word));
    }).reverse();
  });
  protected readonly busy = signal(false);
  protected readonly error = signal('');
  protected readonly view = signal<'live' | 'guided' | 'play'>('live');
  protected readonly index = signal(7);
  protected readonly trial = computed(() => this.view() === 'guided' ? guided : play);
  protected readonly frame = computed(() => this.trial()[this.index()]);
  protected readonly stages = ['Seedling', 'Growing', 'In bud', 'In bloom'];
  protected readonly grades = ['No action', 'Weak grounding', 'Useful move', 'Strong follow-through'];
  protected readonly petals = [0,30,60,90,120,150,180,210,240,270,300,330];

  protected show(view: 'live' | 'guided' | 'play') {
    this.query.set('');
    this.view.set(view);
  }

  protected async toggle(enabled: boolean) {
    if (this.locked || this.busy()) return;
    this.busy.set(true);
    this.error.set('');
    try { await firstValueFrom(this.writes.garden({action: enabled ? 'enable' : 'disable'})); }
    catch (e) { this.error.set(errorText(e)); }
    finally { this.busy.set(false); this.page.reload(); }
  }
}
