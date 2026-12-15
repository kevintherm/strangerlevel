import type { ClientMessage, GameKind, ServerMessage } from '$lib/realtime/protocol';
import { socket } from '$lib/realtime/socket.svelte';
import { send, set } from './ga';

/**
 * Turns what goes over the socket into Google Analytics events, so one file
 * holds every event (AGENTS.md §2, "Analytics"). It reads only a message's
 * type and fixed fields (mood, game, reason, level, how long): never text,
 * ciphers, names or IDs. `send` does nothing until the person said yes.
 */

let searching = 0; // when the search began, while it runs
let met = 0; // when this chat began
let level = 1;
let widened = false;
let live = 0; // when the video call was picked up
let game: GameKind | '' = '';
let phase = '';

const seconds = (since: number) => Math.round((Date.now() - since) / 1000);
const where = (m: object) => ('contact' in m && m.contact ? 'contact' : 'stranger');

function sent(m: ClientMessage) {
  switch (m.t) {
    case 'find':
      searching = Date.now();
      widened = false;
      return send('search_start', { mood: m.mood || 'any' });
    case 'cancel':
      if (searching) send('search_cancel', { waited: seconds(searching) });
      searching = 0;
      return;
    case 'say':
      return send('message_send', { chat: where(m), reply: m.re !== undefined });
    case 'voice':
      return send('voice_note_send', { chat: where(m), seconds: Math.round(m.ms / 1000), reply: m.re !== undefined });
    case 'react':
      if ('text' in m ? m.text : m.cipher) send('reaction', { chat: where(m) });
      return;
    case 'leave':
      return send('chat_leave', { level, seconds: met ? seconds(met) : 0 });
    case 'block':
      return send('block', { chat: where(m) });
    case 'report':
      return send('report', { chat: where(m), reason: m.reason });
    case 'save':
      return send('contact_ask', { level });
    case 'rename':
      return send('contact_rename');
    case 'forget':
      return send('contact_delete');
    case 'game':
      if (m.act === 'invite') send('game_invite', { game: m.game });
      else if (m.act === 'yes') send('game_accept', { game });
      else if (m.act === 'rematch' || m.act === 'quit') send(`game_${m.act}`, { game });
      return;
    case 'call':
      if (m.act === 'ask' || m.act === 'yes' || m.act === 'no') send(`call_${m.act}`);
      return;
  }
}

function received(m: ServerMessage) {
  switch (m.t) {
    case 'hello':
      return set({ signed_in: !!m.signed });
    case 'waiting':
      if (m.wide && !widened) send('search_widened', { waited: searching ? seconds(searching) : 0 });
      widened = !!m.wide;
      return;
    case 'room':
      if (searching) {
        send('match', { waited: seconds(searching), outside_mood: !!m.wide });
        met = Date.now();
      } else {
        // A reload, a dropped connection or a deploy brought the chat back.
        send('chat_rejoin', { level: m.level });
        met ||= Date.now();
      }
      searching = 0;
      level = m.level;
      return;
    case 'xp':
      if (m.contact) return;
      level = m.level;
      if (m.milestone === 'level') send('level_up', { level: m.level });
      return;
    case 'away':
      return send('partner_away');
    case 'back':
      return send('partner_back');
    case 'ended':
      send('chat_end', { reason: m.reason, level, seconds: met ? seconds(met) : 0 });
      met = 0;
      level = 1;
      return;
    case 'banned':
      return send('banned');
    case 'offer':
      if (m.offer === 'saved' && !m.contact) send('contact_saved', { level });
      return;
    case 'game':
      if (m.play.kind) game = m.play.kind;
      if (m.play.phase === 'over' && phase !== 'over') send('game_over', { game, result: m.play.result ?? 'tie' });
      if (m.play.phase === 'play' && phase !== 'play' && phase !== 'pause') send('game_start', { game });
      if (m.play.phase === 'talk' && phase !== 'talk') send('game_start', { game });
      phase = m.play.phase;
      return;
    case 'call':
      if (m.call.state === 'live' && !live) {
        live = Date.now();
        send('call_live');
      } else if (m.call.state !== 'live' && live) {
        send('call_end', { seconds: seconds(live) });
        live = 0;
      }
      return;
  }
}

export function listen() {
  socket.onSend(sent);
  socket.on(received);
}
