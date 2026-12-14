import { afterRenderEffect, Component, computed, DestroyRef, effect, ElementRef, inject, signal, viewChild } from '@angular/core';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { toSignal } from '@angular/core/rxjs-interop';
import { firstValueFrom } from 'rxjs';
import { errorText, read, watchChat, Writes } from '../api/api';
import { READ_ONLY } from '../api/read-only';
import { ChatTurn } from '../api/types';
import { Err } from '../shared/parts';
import { ShortTimePipe } from '../shared/pipes';
import { Icon } from '../design/icon';

@Component({
  selector: 'g-chat', imports: [Err, Icon, RouterLink, ShortTimePipe], templateUrl: './chat.html', styleUrl: './chat.css',
})
export class ChatPage {
  protected index = read.chat();
  private params = toSignal(inject(ActivatedRoute).queryParamMap);
  protected thread = computed(() => this.params()?.get('thread') ?? '');
  protected detail = read.chatThread(this.thread);
  protected wakingId = computed(() => /^waking\.([1-9]\d*)$/.exec(this.thread())?.[1] ?? '');
  protected waking = read.waking(this.wakingId);
  protected browsing = signal(false);
  protected cursors = signal([0]);
  protected recorded = read.recordedChats(() => this.browsing() ? this.cursors().at(-1) : undefined);
  protected older(cursor: number) { this.cursors.update(pages => [...pages, cursor]); }
  protected newer() { this.cursors.update(pages => pages.slice(0,-1)); }
  protected threads = computed(() => this.index.hasValue() ? this.index.value().threads : []);
  protected profiles = computed(() => this.index.hasValue() ? this.index.value().profiles : []);
  private stored = computed(() => this.detail.hasValue() ? this.detail.value().turns : []);
  private partial = signal<ChatTurn | undefined>(undefined);
  protected turns = computed(() => {
    const live = this.partial();
    return this.stored().map(t => t.id === live?.id && t.status === 'generating' ? live : t);
  });
  private generatingId = computed(() => this.stored().find(t => t.status === 'generating')?.id ?? '');
  private transcript = viewChild<ElementRef<HTMLElement>>('transcript');
  protected following = true;
  protected trackScroll(el: HTMLElement) { this.following = el.scrollHeight - el.scrollTop - el.clientHeight < 48; }
  protected title = computed(() => this.waking.hasValue() ? this.waking.value().sensor + ' · waking ' + this.waking.value().id :
    this.threads().find(t => t.id === this.thread())?.title || 'New conversation');
  protected choice = signal('');
  protected selected = computed(() => {
    if (!this.index.hasValue()) return '';
    const index = this.index.value();
    const id = this.choice() || this.stored().at(-1)?.model;
    return index.profiles.some(p => p.id === id) ? id! : index.resident;
  });
  protected mode = signal('auto');
  protected character = signal(false);
  protected thinking = signal(false);
  protected draft = signal('');
  protected error = signal('');
  protected busy = signal(false);
  protected now = signal(Date.now());
  protected demo = inject(READ_ONLY);
  protected generating = computed(() => this.turns().some(t => t.status === 'generating'));
  protected background = computed(() => this.mode() === 'background' ||
    (this.mode() === 'auto' && (this.profiles().find(p => p.id === this.selected())?.rate ?? Infinity) < (this.profiles()[0]?.rate ?? 0)));
  private writes = inject(Writes);
  private router = inject(Router);
  private drafts = new Map<string,string>();
  private retry: {id:string; thread:string; signature:string} | undefined;

  constructor() {
    afterRenderEffect(() => {
      this.turns();
      const el = this.transcript()?.nativeElement;
      if (el && this.following) el.scrollTop = el.scrollHeight;
    });
    if (this.demo) return;
    effect(onCleanup => {
      const id = this.generatingId();
      if (id) onCleanup(watchChat(id, t => this.partial.set(t), () => {
        this.detail.reload(); this.refreshIndex();
      }));
    });
    let ticks = 0;
    const timer = setInterval(() => {
      if (document.hidden) return;
      this.now.set(Date.now());
      if (++ticks % 20 === 0) {
        this.detail.reload();
        if (this.browsing() && this.cursors().length === 1) this.recorded.reload();
      }
      if (Date.now() - this.lastIndex > 5000) this.refreshIndex();
    }, 500);
    inject(DestroyRef).onDestroy(() => clearInterval(timer));
  }
  private lastIndex = Date.now();
  private refreshIndex() { this.lastIndex = Date.now(); this.index.reload(); }
  protected name(id: string) { return this.profiles().find(p => p.id === id)?.name || id || 'Unavailable'; }
  protected duration(ms: number) {
    const seconds = Math.max(0,ms)/1000;
    return seconds < 60 ? seconds.toFixed(1) + ' s' : Math.floor(seconds/60) + ' min ' + Math.floor(seconds%60) + ' s';
  }
  protected async open(id: string) {
    this.following = true;
    this.choice.set('');
    this.drafts.set(this.thread(),this.draft());
    this.draft.set(this.drafts.get(id) ?? '');
    this.error.set('');
    await this.router.navigate([], {queryParams: id ? {thread:id} : {}});
  }
  protected async mark(id: string) {
    try { await firstValueFrom(this.writes.readChat(id)); this.detail.reload(); this.refreshIndex(); }
    catch(e) { this.error.set(errorText(e)); }
  }
  protected async send() {
    const prompt=this.draft().trim();
    if ((this.wakingId() && !this.waking.hasValue()) || !prompt || this.demo || !this.selected() || this.busy() || this.generating()) return;
    this.following = true;
    this.busy.set(true); this.error.set('');
    const signature=JSON.stringify([this.thread(),prompt,this.selected(),this.mode(),this.thinking(),this.character()]);
    if (this.retry?.signature !== signature) this.retry={id:crypto.randomUUID(),thread:this.thread() || crypto.randomUUID(),signature};
    const {id,thread}=this.retry;
    try {
      await firstValueFrom(this.writes.sendChat({id,thread,prompt,model:this.selected(),mode:this.mode(),thinking:this.thinking(),character:this.character()}));
      this.retry=undefined; this.draft.set(''); this.drafts.delete(this.thread());
      await this.router.navigate([], {queryParams:{thread}});
      this.refreshIndex(); this.detail.reload(); this.now.set(Date.now());
    } catch(e) { this.error.set(errorText(e)); } finally { this.busy.set(false); }
  }
}
