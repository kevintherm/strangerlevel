import { i18n, type Key } from '$lib/i18n/i18n.svelte';
import { moodNames } from '$lib/mood/mood.svelte';

const locale = () => (i18n.lang === 'id' ? 'id-ID' : 'en-US');

export const num = (n: number) => n.toLocaleString(locale());

export const pct = (part: number, whole: number) => (whole > 0 ? Math.round((part / whole) * 100) : 0);

/** "16 Nov" for a YYYY-MM-DD day. */
export const shortDay = (day: string) =>
  new Date(`${day}T12:00:00`).toLocaleDateString(locale(), { day: 'numeric', month: 'short' });

/** "14 Jan 2027". */
export const longDay = (at: string) =>
  new Date(at).toLocaleDateString(locale(), { day: 'numeric', month: 'short', year: 'numeric' });

const time = (d: Date) => d.toLocaleTimeString(locale(), { hour: '2-digit', minute: '2-digit' });

/** "Hari ini 21.42", "Kemarin 20.15", then the date and time. */
export function when(at: string, now = new Date()): string {
  const d = new Date(at);
  const days = Math.round((startOf(now) - startOf(d)) / 86_400_000);
  if (days === 0) return i18n.t('adminTodayAt', { time: time(d) });
  if (days === 1) return i18n.t('adminYesterdayAt', { time: time(d) });
  return `${d.toLocaleDateString(locale(), { day: 'numeric', month: 'short' })} ${time(d)}`;
}

const startOf = (d: Date) => new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime();

/** How long a chat has run: "Baru mulai", "14 menit", "1 jam 12 menit". */
export function lasted(began: string, now = Date.now()): string {
  const minutes = Math.floor((now - new Date(began).getTime()) / 60_000);
  if (minutes < 1) return i18n.t('adminJustStarted');
  if (minutes < 60) return i18n.t('adminMinutes', { n: minutes });
  return i18n.t('adminHours', { h: Math.floor(minutes / 60), m: minutes % 60 });
}

/** An average length: "6 menit", or seconds under a minute. */
export function minutes(seconds: number): string {
  return seconds < 60 ? i18n.t('adminSeconds', { n: seconds }) : i18n.t('adminMinutes', { n: Math.round(seconds / 60) });
}

/** Days until a ban ends, rounded up. */
export const daysLeft = (until: string, now = Date.now()) =>
  Math.max(1, Math.ceil((new Date(until).getTime() - now) / 86_400_000));

export const moodName = (m: string) => (m in moodNames ? i18n.t(moodNames[m as keyof typeof moodNames]) : m);

const reasons = ['spam', 'abuse', 'sexual', 'minor', 'other'];
export const reasonName = (r: string) => (reasons.includes(r) ? i18n.t(`reason_${r}` as Key) : r);

export const levelName = (l: number) => i18n.t(`level${Math.min(4, Math.max(1, l))}` as Key);
