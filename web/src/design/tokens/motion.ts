// Durations in ms. Everything that moves respects prefers-reduced-motion.
export const duration = {
  fast: 150,
  base: 250,
  slow: 400,
  march: 900,
  nudge: 1800,
  ring: 2400, // searching pulse
  milestone: 4000, // how long the level bar stays after a milestone
  hint: 3000, // how long a short hint stays, like the locked mic's
  hold: 450, // press and hold, e.g. on a message to react
  flash: 1400, // a message lights up after tapping a quote of it
  micWait: 1200, // the browser hasn't answered the mic prompt yet: say where it is
  gain: 1600, // the "+1" and the bar's flash when a turn counts
  inkBatch: 50, // a drawing goes out in pieces this often
  ringing: 1400, // the pulse around an incoming video call
  flagCycle: 1600, // the home hero's stranger flag changes this often
  beat: 1000, // the count-in and the next letter pulse once a second
} as const;

export const easing = {
  standard: 'cubic-bezier(0.2, 0, 0, 1)',
  emphasized: 'cubic-bezier(0.05, 0.7, 0.1, 1)',
  exit: 'cubic-bezier(0.3, 0, 1, 1)',
  spring: 'cubic-bezier(0.34, 1.56, 0.64, 1)', // overshoots a little: pickers and badges popping in
} as const;
