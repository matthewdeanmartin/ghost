import { provideRouter, withDisabledInitialNavigation } from '@angular/router';
import { applicationConfig, Meta, moduleMetadata, StoryObj } from '@storybook/angular-vite';
import { AttemptRubric } from '../src/app/shared/attempt-rubric';
import { By, Err, Legend, Raw } from '../src/app/shared/parts';
import { Spark } from '../src/app/shared/spark';

const meta: Meta = {
  title: 'Ghost/Components',
  decorators: [
    moduleMetadata({ imports: [AttemptRubric, By, Err, Legend, Raw, Spark] }),
    applicationConfig({ providers: [provideRouter([], withDisabledInitialNavigation())] }),
    (story, context) => {
      const view = story();
      return { ...view, props: { ...view.props, theme: context.globals['theme'] },
        template: `<main class="specimen" [attr.data-theme]="theme">${view.template}</main>` };
    },
  ],
};
export default meta;

export const FindingsTable: StoryObj = {
  render: () => ({
    template: `<h1>Findings</h1>
      <table><tr><th>Sensor</th><th>Severity</th><th>Written by</th></tr>
      <tr><td>Disk</td><td><span class="tag sev-warn">warning</span></td><td><g-by rule="disk.low" /></td></tr>
      <tr><td>Memory</td><td><span class="tag sev-info">info</span></td><td><g-by model="Granite" voice="v3-household" /></td></tr>
      </table>`,
  }),
};
export const Diagnostics: StoryObj = {
  render: () => ({
    props: { points: [{ at: '2026-05-16', value: 30 }, { at: '2026-05-17', value: 24 }, { at: '2026-05-18', value: 26 }] },
    template: `<h1>Diagnostics</h1><g-err error="reading unavailable" what="disk space" />
      <h2>Disk space</h2><g-spark [points]="points" unit=" GB" label="Free disk space in GB" />
      <h2>Conversation map</h2><g-legend /><g-raw text="Example diagnostic record" [inline]="true" />
      <p>Attempt 1 · <g-attempt-rubric reason="echo" label="rejected: echo" task="reflection" /></p>`,
  }),
};
