import { Component, input } from '@angular/core';

const RUBRICS: ReadonlyMap<string, string> = new Map([
  ['echo', 'The task’s validator found text copied from its input. The amount of overlap allowed depends on the task.'],
  ['repetition', 'The validator detected a loop in the reply. In findings and container notes, it flags a normalized fragment of 8 bytes or more that appears twice, or a shorter fragment that appears three times.'],
  ['grammar', 'The validator reported a parse or grammar error. Check the original reply against the format requested in the prompt.'],
  ['severity', 'The validator reported a problem with severity, such as a missing severity line or a value outside the allowed choices.'],
  ['other', 'A task-specific check rejected the reply. The transcript records a general label, so open the waking to compare the original reply with the prompt.'],
  ['void', 'The model returned no usable reply text. The harness can retry this attempt.'],
  ['transport', 'The request to the model server failed. The harness stops trying this request when it encounters a transport error.'],
]);

export function attemptRubric(reason: string, task = '', voice = ''): string | null {
  if (!reason || reason === 'accepted') return null;
  if (reason === 'echo') {
    switch (task) {
      case 'reflection':
      case 'reckoning':
        return 'The validator found a verbatim run of whole words spanning at least 60 bytes in the reply and its context. Quoted observations or weekly entries have a separate check that allows a quote under half the field.';
      case 'lab_idea':
        return 'The proposed title consisted entirely of items the model was given as input.';
      case 'docker_cpu':
        return 'The selected container’s note shared at least 40 consecutive bytes with the system or task prompt after lowercasing and collapsing whitespace.';
      default:
        if (task && voice && voice !== 'v4-ghost') {
          return 'The finding shared at least 40 consecutive bytes with the system or task prompt after lowercasing and collapsing whitespace.';
        }
    }
  }
  return RUBRICS.get(reason) ?? 'The transcript records this reason code. Open the waking to compare the original reply with the prompt.';
}

@Component({
  selector: 'g-attempt-rubric',
  template: `
    @if (explanation(); as copy) {
      <button class="rubric-link" type="button" [popoverTargetElement]="rubric">{{ label() || reason() }}</button>
      <span class="rubric-popup" popover #rubric>
        <strong>{{ label() || reason() }}</strong>
        <span class="rubric-copy">{{ copy }}</span>
        <button type="button" [popoverTargetElement]="rubric" popovertargetaction="hide">Close</button>
      </span>
    } @else {
      {{ label() || reason() }}
    }`,
  styles: `
    .rubric-link {
      appearance: none;
      padding: 0;
      border: 0;
      background: transparent;
      color: inherit;
      font: inherit;
      cursor: pointer;
      text-decoration: underline dotted;
      text-underline-offset: 0.18em;
    }
    .rubric-popup {
      box-sizing: border-box;
      width: min(28rem, calc(100vw - 2rem));
      padding: 1rem;
      border: 1px solid var(--line);
      border-radius: var(--radius);
      background: var(--surface);
      color: var(--ink);
      box-shadow: var(--overlay-shadow);
      font: 400 0.875rem/1.5 system-ui, sans-serif;
    }
    .rubric-copy { display: block; margin: 0.5rem 0 1rem; }
  `,
})
export class AttemptRubric {
  reason = input.required<string>();
  label = input('');
  task = input('');
  voice = input('');
  protected explanation = () => attemptRubric(this.reason(), this.task(), this.voice());
}
