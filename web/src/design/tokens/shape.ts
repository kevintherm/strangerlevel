// Corner radii. Nested shapes follow: inner = outer - gap (AGENTS.md §4.1).
export const radius = {
  xs: 6,
  s: 10,
  m: 16,
  l: 22,
  xl: 28,
  frame: 44,
  // Floating panels inside the frame: frame radius minus their inset.
  panel: 32, // inset spacing.s (12)
  sheet: 36, // inset spacing.xs (8)
  inSheet: 26, // a row inside a sheet: sheet minus layout.glassPad (10)
  bubble: 20, // chat bubbles; the corner by the sender is xs
  quote: 12, // a quoted message inside a bubble: bubble minus its 8 inset
  controls: 38, // the call's controls: a 56px button plus the 10px inset
  pip: 20, // your own video in a call
  pill: 999,
  card: 24, // the admin dashboard's cards
  navItem: 14, // an admin menu item
} as const;

export const size = {
  touch: 44,
  chip: 44,
  button: 64,
  buttonM: 52,
  avatar: 38,
  avatarM: 40,
  avatarL: 52, // a contact in the list
  badge: 22, // a count of new messages
  step: 32, // a level's number in the home's level journey
  glow: 280, // the aqua glow in the home's corner
  iconS: 16,
  iconM: 20,
  iconL: 24,
  // Voice note waveforms.
  wave: 28,
  react: 28, // the reaction badge under a bubble
  emojiSheet: 560, // the sheet of every emoji, on a tall enough screen
  dragSlop: 10, // how far a press may move and still be a press
  swipe: 64, // how far a message slides right to start a reply
  replyIcon: 32, // the arrow that appears beside a message being swiped
  waveBar: 3,
  waveGap: 2,
  barGap: 2, // between the admin chart's bars
  recDot: 10,
  hold: 64, // the voice note button grows under the finger while held
  slideCancel: 96, // how far left a held voice note slides to be thrown away
  slideLock: 72, // how far up it slides to keep recording without holding
  tile: 104, // a choice in the composer's + tray
  switchW: 52, // an on or off switch
  switchH: 32,
  knob: 24, // the switch's dot: switchH minus a 4px inset each side
  // Lv 3 games.
  option: 80, // a This or That pick
  versus: 96, // each player on the versus screen
  countIn: 112, // the 3, 2, 1 ring
  letter: 80, // Word Chain's next letter
  heart: 18, // a life
  ring: 4, // the turn timer's stroke
  underline: 3, // the last letter of a Word Chain word
  swatch: 3, // the ring around the picked ink
  // Lv 4 video call.
  callButton: 56,
  pipWidth: 104,
  pipHeight: 148,
  pipTop: 92, // under the call's top bar
} as const;
