import type { color } from './color';
import type { glass } from './surface';

type Override<T> = { [K in keyof T]?: string };

/**
 * Light mode: only the values that differ from dark. The phone's own
 * light/dark setting picks one (prefers-color-scheme). Aqua stays the accent
 * fill; as text it turns deep teal, since pale aqua on white can't be read.
 */
export const light: { color: Override<typeof color>; glass: Override<typeof glass> } = {
  color: {
    bg: '#F2F7F7',
    surface: '#FFFFFF',
    surface2: '#E3EDED',
    text: '#0E1718',
    muted: '#4E6566',
    border: '#CFDDDD',
    rope: '#A9BDBD',
    accentText: '#1D6A6E',
    online: '#17875A',
    danger: '#B93A32',
    onDanger: '#FFFFFF',
    dangerSoft: 'rgba(185, 58, 50, 0.1)',
    fill: 'rgba(14, 23, 24, 0.06)',
    accentLine: 'rgba(29, 106, 110, 0.3)',
    accentSoft: 'rgba(29, 106, 110, 0.12)',
    scrim: 'rgba(14, 23, 24, 0.32)',
    fade: 'rgba(242, 247, 247, 0.96)',
    fadeClear: 'rgba(242, 247, 247, 0)',
    waveDim: 'rgba(78, 101, 102, 0.35)',
    paper: '#FFFFFF',
    hole: '#E3EDED',
    holeShade: 'rgba(14, 23, 24, 0.14)',
    exact: '#1F9D6B',
    onExact: '#FFFFFF',
    present: '#D69E2E',
    onPresent: '#FFFFFF',
    absent: '#D2DFDF',
    keyBg: '#DCE8E8',
  },
  glass: {
    fill: 'rgba(255, 255, 255, 0.78)',
    edge: 'rgba(255, 255, 255, 0.9)',
    border: 'rgba(14, 23, 24, 0.08)',
  },
};
