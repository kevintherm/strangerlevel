import { i18n } from '$lib/i18n/i18n.svelte';
import type { ContactInfo } from '$lib/realtime/protocol';

export function countryName(code: string) {
  try {
    return code ? (new Intl.DisplayNames([i18n.lang], { type: 'region' }).of(code) ?? '') : '';
  } catch {
    return '';
  }
}

/** The private name the person gave a contact, or "Kenalan dari Jepang". */
export function contactName(k: Pick<ContactInfo, 'name' | 'country'>) {
  if (k.name) return k.name;
  const country = countryName(k.country);
  return country ? i18n.t('defaultName', { country }) : i18n.t('defaultNameNoCountry');
}

const startOfDay = (t: number) => new Date(t).setHours(0, 0, 0, 0);
const dayMs = 86_400_000;

/** "Hari ini", "Kemarin", a weekday within a week, then the date. */
export function dayLabel(at: number, now = Date.now()) {
  const days = Math.round((startOfDay(now) - startOfDay(at)) / dayMs);
  if (days <= 0) return i18n.t('today');
  if (days === 1) return i18n.t('yesterday');
  if (days < 7) return new Date(at).toLocaleDateString(i18n.lang, { weekday: 'long' });
  return new Date(at).toLocaleDateString(i18n.lang, { day: 'numeric', month: 'short' });
}

/** The time in the contacts list: the clock today, else the day. */
export function listTime(at: number, now = Date.now()) {
  if (startOfDay(now) === startOfDay(at)) return new Date(at).toLocaleTimeString(i18n.lang, { hour: '2-digit', minute: '2-digit' });
  return dayLabel(at, now);
}

export const sameDay = (a: number, b: number) => startOfDay(a) === startOfDay(b);
