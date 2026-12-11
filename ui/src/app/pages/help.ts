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

<p>The ghost runs a small post office beside this site: SMTP for Thunderbird to send, POP3 for it
  to fetch. It listens on 127.0.0.1 only, answers only programs running as your Windows user, and
  delivers only on this machine. Mail to any other address is refused, so nothing leaves the laptop.</p>

<h2>From Ghost / Inbox</h2>
<p>This is your local inbox for letters from Ghost. The To address identifies you, even when it is also
  your usual email address. Thunderbird fetches these letters from this laptop. Ghost receives
  your replies in a separate mailbox.</p>
<p>In Thunderbird Account Settings, use <strong>From Ghost</strong> as the production account name.
  For a separate canary account, use <strong>From Ghost (canary)</strong>. New letters carry
  <code>[prod]</code>, <code>[canary]</code> or <code>[unit test]</code> in the subject.</p>

<h2>Already set up</h2>
<p>This laptop's Thunderbird was configured on 2026-12-10 (a backup of its <code>prefs.js</code> sits
  beside it) and tested: it fetched the ghost's letters over POP3. It checks every minute.</p>

<h2>To set it up again by hand</h2>
<table class="settings">
  <tr><th></th><th>production</th><th>canary</th></tr>
  <tr><td>incoming: POP3, server 127.0.0.1, port</td><td class="mono">1110</td><td class="mono">1111</td></tr>
  <tr><td>outgoing: SMTP, server 127.0.0.1, port</td><td class="mono">2525</td><td class="mono">2526</td></tr>
</table>
<ul>
  <li>Your address: the correspondence address in the ghost's config. Replies from any other address are
    refused.</li>
  <li>Incoming: user name <code>reader</code>, connection security none, normal password. Any password
    works; the post office knows you by your Windows user. Tick "remember".</li>
  <li>Incoming: leave messages on the server. The post office never deletes; the letters are the
    record this site shows.</li>
  <li>Outgoing: connection security none, no authentication.</li>
</ul>

<h2>Writing to the ghost</h2>
<p>Reply to any letter: it goes to <code>ghost&#64;localhost</code>. The next wake-up reads it, the
  next letter starts "I read your letter of …", and the ghost's note to you may answer. Write in your own words.
  For decisions, follow the letter’s Approvals link and choose Approve, Reject or Defer there.
  What you wrote is on the
  <a routerLink="/ghost/mail">mail page</a> under "From you".</p>

<h2>Why not the Maildir directly</h2>
<p class="note">Tested on 2026-12-10 with Thunderbird 162: it reads only a folder's <code>cur</code>
  directory, and a letter written after it indexes a folder stays hidden until the folder is
  repaired by hand. So the ghost delivers through a post office instead.</p>
@if (r.hasValue()) {
  <p class="note">This site's mailbox: <code>{{ r.value().dir }}</code>.</p>
}
`,
})
export class HelpThunderbirdPage {
  protected r = read.mail();
}
