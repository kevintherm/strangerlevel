import type { IconName } from '$lib/components/Icon.svelte';
import { i18n } from '$lib/i18n/i18n.svelte';

/** Who said no: the browser, for this site; or the phone, for the whole browser. */
export type Blocked = 'site' | 'phone';

/**
 * Finds out who refused the mic or camera. A browser that has this site
 * blocked says "denied"; one that would still ask (or allows it) and got a
 * no anyway was stopped by the phone's own settings, where the site can't
 * ask at all.
 */
export async function blockedBy(name: 'microphone' | 'camera'): Promise<Blocked> {
  try {
    const status = await navigator.permissions.query({ name: name as PermissionName });
    return status.state === 'denied' ? 'site' : 'phone';
  } catch {
    return 'site'; // a browser that can't say (Firefox): its own setting is likelier
  }
}

/** The steps to allow it again, for the sheet. */
export function allowSteps(blocked: Blocked, cam: boolean): [IconName, string, string][] {
  const what = i18n.t(cam ? 'whatCam' : 'whatMic');
  const reload: [IconName, string, string] = ['three', i18n.t('allowReload'), i18n.t('allowReloadBody')];
  if (blocked === 'phone') {
    return [
      ['one', i18n.t('allowPhone1'), i18n.t('allowPhone1Body')],
      ['two', i18n.t('allowPhone2', { what }), i18n.t('allowPhone2Body')],
      reload,
    ];
  }
  return [
    ['one', i18n.t('allowSite1'), i18n.t('allowSite1Body')],
    ['two', i18n.t('allowSite2', { what }), i18n.t(cam ? 'allowCamBody' : 'allowSite2Body')],
    reload,
  ];
}
