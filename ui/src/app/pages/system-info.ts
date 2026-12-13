import { Component } from '@angular/core';
import hp from '../../../../models/hp-mini/hardware.json';
import reference from '../reference-hardware.json';

// The Windows build supplies its own capture. Pages uses the reviewed laptop snapshot.
declare const GHOST_HARDWARE: typeof reference;
const local = typeof GHOST_HARDWARE !== 'undefined';

@Component({
  selector: 'g-system-info',
  templateUrl: './system-info.html',
  styleUrl: './system-info.css',
})
export class SystemInfoPage {
  protected readonly local = local;
  protected mini = false;
  protected get hw() { return local ? GHOST_HARDWARE : this.mini ? hp : reference; }
  protected get provenance() { return local ? 'Build machine' : this.mini ? 'B-G9' : 'Lenovo Ghost'; }
  protected get totalMemory() { return this.hw.memory.reduce((sum, module) => sum + module.bytes, 0); }
  protected capacity(bytes: number): string {
    const gib = 1024 ** 3;
    const unit = bytes >= gib ? 'GiB' : 'MiB';
    const value = bytes / (unit === 'GiB' ? gib : 1024 ** 2);
    return value.toLocaleString('en-US', { maximumFractionDigits: 1 }) + ' ' + unit;
  }
}
