import type { Preview } from '@storybook/angular-vite';
import { DEFAULT_THEME, THEMES } from '../src/app/design/themes';
import '../src/styles.css';

const preview: Preview = {
  parameters: { layout: 'fullscreen' },
  globalTypes: {
    theme: {
      description: 'Appearance',
      toolbar: {
        icon: 'paintbrush', dynamicTitle: true,
        items: THEMES.map(({ id, name }) => ({ value: id, title: name })),
      },
    },
  },
  initialGlobals: { theme: DEFAULT_THEME },
};
export default preview;
