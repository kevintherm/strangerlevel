import { chat } from '$lib/chat/chat.svelte';
import { talking } from '$lib/chat/talk.svelte';
import { i18n } from '$lib/i18n/i18n.svelte';
import { contacts } from './contacts.svelte';
import { contactName } from './names';
import { talk } from './talk.svelte';

/**
 * The other person's private name once they're a contact: in their contact
 * chat, or in the stranger chat once you saved each other. Undefined while
 * they're still a stranger.
 */
export function savedName(): string | undefined {
  if (talking.now === talk) {
    const k = contacts.find(talk.id);
    return k ? contactName(k) : undefined;
  }
  if (contacts.offer !== 'saved') return undefined;
  // Saved, before the list with their name has come back: "Kenalan dari …".
  return contactName(contacts.find(contacts.saved) ?? { name: '', country: chat.country });
}

/** What to call the other person: their saved name, else "Orang asing". */
export const partnerName = () => savedName() ?? i18n.t('stranger');

/** The other person's country code, whether stranger or saved contact. */
export const partnerCountry = () => (talking.now === talk ? (contacts.find(talk.id)?.country ?? '') : chat.country);
