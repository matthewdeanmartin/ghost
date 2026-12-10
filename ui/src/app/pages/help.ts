import { Component } from '@angular/core';
import { RouterLink } from '@angular/router';
import { read } from '../api/api';
import { Err } from '../shared/parts';

/**
 * Reading the ghost's letters in Thunderbird. Every claim here was tested on
 * 2026-12-10 against Thunderbird 162, in a throwaway profile driven headless.
 */
@Component({
  selector: 'g-help-thunderbird',
  imports: [Err, RouterLink],
  template: `
<h1>reading the ghost's mail in Thunderbird</h1>
<g-err [error]="r.error()" what="the mail" />

<div class="warn">
  <b>Not yet.</b> Thunderbird can't show the ghost's letters as they are written today,
  so don't change Thunderbird's settings for the ghost yet. Until then, read them on the
  <a routerLink="/ghost/mail">mail page</a>.
</div>

<h2>What was tested</h2>
<p>On 2026-12-10, with Thunderbird 162, a throwaway profile, and an account set to store
  one file per message (Maildir) and pointed at a copy of the ghost's mail folder:</p>
<ul>
  <li>Thunderbird reads only a folder's <code>cur</code> directory. The ghost delivers to
    <code>new</code>, as the Maildir standard says, so its letters never show.</li>
  <li>The account's own directory is not a folder. Its <code>cur</code>, <code>new</code>
    and <code>tmp</code> show up as three empty folders with those names.</li>
  <li>A letter written after Thunderbird has indexed a folder stays hidden, even after a
    restart, until the folder is repaired by hand (folder Properties, Repair Folder).</li>
  <li>The older one-file-per-folder format (mbox), which your Local Folders already use,
    shows an added letter only after Thunderbird restarts. Writing into Thunderbird's own
    files while it compacts them can lose letters.</li>
</ul>
<p class="note">The fix is planned with S33, talking back by mail. These instructions will
  change once it's built.</p>

<h2>Where the letters are</h2>
@if (r.hasValue()) {
  <p>This site's mail folder: <code>{{ r.value().dir }}</code>. Production's is
    <code>%USERPROFILE%\\.ghost\\mail</code>; the canary's is
    <code>%USERPROFILE%\\.ghost-canary\\mail</code>. Each letter is a plain message file in
    <code>new</code>. Windows can't open them by double-click, but Thunderbird's
    <i>File, Open, Saved Message</i> can, one at a time.</p>
}
`,
})
export class HelpThunderbirdPage {
  protected r = read.mail();
}
