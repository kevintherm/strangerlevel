// Mirrors server/domain/mood. Change both together.
export const moods = ['any', 'chill', 'deep', 'vent', 'flirt'] as const;
export type Mood = (typeof moods)[number];

const key = 'mood';
const saved = typeof localStorage !== 'undefined' ? localStorage.getItem(key) : null;

/** What this person wants to talk about, picked on the home screen and remembered on the device. */
class Picked {
  current = $state<Mood>(moods.find((m) => m === saved) ?? 'any');

  pick = (m: Mood) => {
    this.current = m;
    localStorage.setItem(key, m);
  };
}

export const mood = new Picked();
