import { Pipe, PipeTransform, inject } from '@angular/core';
import { DomSanitizer, SafeHtml } from '@angular/platform-browser';

/** "Dec 9 15:20" in local time, like the classic pages. */
@Pipe({ name: 'shortTime' })
export class ShortTimePipe implements PipeTransform {
  transform(s: string | null | undefined): string {
    if (!s) return '';
    const d = new Date(s);
    if (isNaN(d.getTime())) return s.length >= 16 ? s.slice(0, 16) : s;
    const mon = d.toLocaleString('en-US', { month: 'short' });
    const hh = String(d.getHours()).padStart(2, '0');
    const mm = String(d.getMinutes()).padStart(2, '0');
    return `${mon} ${d.getDate()} ${hh}:${mm}`;
  }
}

/** The tag class for a severity. */
@Pipe({ name: 'sevClass' })
export class SevClassPipe implements PipeTransform {
  transform(s: string): string {
    return s === 'critical' ? 'sev-crit' : s === 'warning' ? 'sev-warn' : 'sev-info';
  }
}

@Pipe({ name: 'short' })
export class ShortPipe implements PipeTransform {
  transform(s: string, n: number): string {
    return s.length <= n ? s : s.slice(0, n) + '...';
  }
}

/**
 * THE ONE BYPASS of Angular's sanitizer in this app. Use it for the
 * conversation map (`mapSvg`) and for nothing else.
 *
 * Why this is safe: the map is drawn by Go (src/internal/web/convmap.go), and
 * every label in it is text Go wrote, never the model's
 * (TestV1WakingEscapesModelText). Why it is needed: the sanitizer strips SVG
 * outright. Markdown (`*Html` fields) must NOT come through here; bind it with
 * plain [innerHTML] so Angular sanitises it a second time.
 */
@Pipe({ name: 'goMap' })
export class GoMapPipe implements PipeTransform {
  private sanitizer = inject(DomSanitizer);
  transform(svg: string): SafeHtml {
    return this.sanitizer.bypassSecurityTrustHtml(svg);
  }
}
