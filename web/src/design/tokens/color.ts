// Dark, the default. Light overrides live in theme.ts. Text on `accent` uses
// `onAccent`; aqua as text or an icon uses `accentText`. Contrast: AGENTS.md §3.
export const color = {
  bg: '#0E1718',
  surface: '#172324',
  surface2: '#1D2B2C',
  text: '#E9F4F4',
  muted: '#A3BAB9',
  border: '#2E4243',
  rope: '#4D6667',
  accent: '#85CED1',
  onAccent: '#0B3437',
  accentText: '#85CED1', // aqua as text, icons and outlines
  online: '#3DBE8B',
  danger: '#F2867E',
  onDanger: '#3A0F0B', // text on a danger fill, like a count badge
  dangerSoft: 'rgba(242, 134, 126, 0.16)', // behind a danger icon
  // Translucent layers.
  fill: 'rgba(255, 255, 255, 0.08)', // controls sitting on glass
  accentLine: 'rgba(133, 206, 209, 0.35)', // a card's edge when it celebrates
  accentSoft: 'rgba(133, 206, 209, 0.16)', // behind accent text, e.g. the level badge
  scrim: 'rgba(5, 10, 11, 0.6)', // behind a sheet
  glow: 'rgba(133, 206, 209, 0.22)', // the blurred aqua light in the home's corner
  fade: 'rgba(14, 23, 24, 0.96)', // scroll edge behind floating bars
  fadeClear: 'rgba(14, 23, 24, 0)',
  // Voice notes: the part of a waveform not played yet.
  waveDim: 'rgba(163, 186, 185, 0.4)',
  onAccentDim: 'rgba(11, 52, 55, 0.35)', // on my own aqua voice note
  onAccentSoft: 'rgba(11, 52, 55, 0.12)', // a quote inside my own aqua bubble
  flash: 'rgba(255, 255, 255, 0.6)', // sweeps over the aqua level bar when a turn counts
  accentTrack: 'rgba(133, 206, 209, 0.3)', // behind the sending ring
  // Doodle Duel: the paper and its four inks, the same in both themes.
  paper: '#F7FBFB',
  ink0: '#0E1718',
  ink1: '#E5484D',
  ink2: '#2F80ED',
  ink3: '#F2A93B',
  // Four in a Row: empty slot on the board.
  hole: '#0E1718',
  holeShade: 'rgba(0, 0, 0, 0.25)',
  // Wordle Duel: exact, wrong spot, absent, and keyboard keys.
  exact: '#3DBE8B',
  onExact: '#07271A',
  present: '#E8B84B',
  onPresent: '#2B1F04',
  absent: '#233334',
  keyBg: '#243536',
  // The Lv 4 video call: always dark, since it shows video.
  callBg: '#0B1011',
  callText: '#F4FAFA',
  callMuted: '#C2D3D3',
  callGlass: 'rgba(20, 30, 31, 0.72)',
  callFill: 'rgba(255, 255, 255, 0.14)',
  callShade: 'rgba(5, 9, 10, 0.55)', // over the top and bottom of the video, so the bars read
  callShadeClear: 'rgba(5, 9, 10, 0)',
  callPip: 'rgba(255, 255, 255, 0.5)', // the edge of your own small video
  hangUp: '#C93C34',
  onHangUp: '#FFFFFF',
} as const;
