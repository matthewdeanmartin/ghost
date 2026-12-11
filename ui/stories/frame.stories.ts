import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { provideLocationMocks } from '@angular/common/testing';
import { inject, provideAppInitializer } from '@angular/core';
import { provideRouter, Router, RouterOutlet, withComponentInputBinding } from '@angular/router';
import { applicationConfig, Meta, moduleMetadata, StoryObj } from '@storybook/angular-vite';
import { useGlobals } from 'storybook/preview-api';
import { routes } from '../src/app/app.routes';
import { Frame } from '../src/app/design/frame';
import { Theme } from '../src/app/design/themes';
import { fixtureApi, shell } from './fixtures';

const startAt = (path: string) => applicationConfig({ providers: [
  provideAppInitializer(() => inject(Router).navigateByUrl(path)),
] });

const meta = {
  title: 'Ghost/Navigation', component: Frame,
  decorators: [
    moduleMetadata({ imports: [Frame, RouterOutlet] }),
    applicationConfig({ providers: [
      provideRouter(routes, withComponentInputBinding()), provideLocationMocks(),
      provideHttpClient(withInterceptors([fixtureApi])),
    ] }),
    (story, context) => {
      const [, update] = useGlobals();
      const view = story();
      return { ...view, props: { ...view.props, theme: context.globals['theme'],
        select: (theme: Theme) => update({ theme }) } };
    },
  ],
  render: args => ({
    props: args,
    template: `<g-frame [theme]="theme" (themeChange)="select($event)" [shell]="shell">
      <router-outlet /></g-frame>`,
  }),
  args: { shell },
} satisfies Meta<Frame>;

export default meta;
type Story = StoryObj<Frame>;
export const Today: Story = { decorators: [startAt('/')] };
export const DesktopPreview: Story = { decorators: [startAt('/files/desktop')] };
export const RunHistory: Story = { decorators: [startAt('/work/runs')] };
export const CanaryOffline: Story = {
  decorators: [startAt('/observe/findings')],
  args: { shell: { ...shell, up: false, canary: true } },
};
