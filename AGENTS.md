# AGENTS.md — StrangerLevel

The single source of truth for this project. Every agent (Claude, Codex, Cursor, …) reads this before doing anything, and updates it when something is decided.

- Repo: https://github.com/kevintherm/strangerlevel ("Level up with strangers.")
- VPS: Sumopod. Domain: not chosen yet.
- Design mockup (Claude canvas, private to the owner): https://claude.ai/artifact/KHHQP2UAaxCFNn6ZUAArdb
- Last updated: 2026-12-15

How to read this file:

- **DECIDED**: the owner chose this. Follow it. Do not change it without asking.
- **IN MOCKUP**: shown in the mockup and not objected to, but never explicitly confirmed. Treat it as the default and confirm before building anything expensive on it.
- **PROPOSED**: an agent's suggestion. Not binding.
- **OPEN**: needs the owner's decision (see §7). Never guess these. Ask.

---

## 1. What the app is

StrangerLevel is an anonymous chat web app that pairs you with a random stranger, like twostrangers.xyz (which went viral on Threads in Dec 2026). The difference: **the conversation levels up.** You start with anonymous text only, and the longer and more genuinely two people talk, the more opens up: voice notes, then games, then video calls. Along the way both people can choose to save each other as contacts.

Problems with twostrangers that StrangerLevel fixes (from Threads feedback):

1. People hit back or exit by accident and lose someone they clicked with forever, then go hunting for them on Threads.
2. Plain text chat goes stale. There's nothing that helps a good conversation last longer.
3. There's no way to keep a good connection.

Timing matters: the trend is hot now. **Ship fast. Scope ruthlessly.**

## 2. Product decisions

### Core loop

| Topic | Decision | Status |
|---|---|---|
| Matching | Random 1:1 stranger, anonymous, no account to start | DECIDED |
| Leveling | 4 levels; each unlocks more ways to talk | DECIDED |
| Level visibility | The level, its bar and the count ("8 / 12") stay in the chat header the whole chat (owner, 2026-12-14; it used to show only at milestones). Past Lv 4 the count keeps going with a 50-turn bar (`level.BeyondStep`) and a milestone hint every 50 turns ("Udah {n} balasan bareng"), no new levels, in both stranger and contact chats (owner, 2026-12-14). Every counted turn, from either person, pops a "+1" by the count and flashes the bar, with a short buzz on Android. A message that doesn't count gets nothing; after someone's 3rd message in a row, a tip says once per chat that XP grows again when the other replies. The hint line shows after a milestone (halfway, level up, every 50 turns past Lv 4) and in the last 2 turns before a level ("2 lagi, voice note kebuka"). Screen readers hear the hints, not every +1. Built 2026-12-14 | DECIDED |
| XP source | Balanced back-and-forth: XP only grows when **both** people keep talking; one side spamming doesn't level up | DECIDED (formula PROPOSED below) |
| Encryption | **End-to-end encrypted** after the first few messages, like twostrangers. The server only relays text it can't read. Saved contacts' chats are the exception (see "Contacts and history") | DECIDED |
| Encryption notice | The chat says so (owner, 2026-12-14): under the start time, "6 pesan pertama belum terenkripsi"; right after the 6th message, a notice "Mulai dari sini, terenkripsi end-to-end" that opens a sheet on why (reports), what's locked, and that saving contacts ends it. Built 2026-12-14 | DECIDED |
| Chat history on the server | None for strangers. Chats between two people who **saved each other as contacts** are kept on the server, **readable** (owner, 2026-12-14), and so is the stranger chat they saved each other in, from its first message (owner, 2026-12-15). Built 2026-12-14 and 2026-12-15 | DECIDED |
| Save as contacts | Both people can save each other as contacts at **Lv 2**, only when **both agree** (owner, 2026-12-14); that unlocks a history of their chats. No login needed: without one, contacts are linked to the browser. Signing in with Google is optional and keeps them on any phone (owner, 2026-12-14). Mockup approved and built 2026-12-14 | DECIDED |
| "Get closer" at Lv 4 | Replaced by saving contacts earlier | PROPOSED |
| Accidental exit | Rejoin the same chat within **5 minutes**, at every level. What must never be lost is the **match itself**: during the window the partner is held, not sent back to matchmaking | DECIDED |
| Mood matching | **Back on** (owner, 2026-12-13), built the same day. Five moods on the home screen: Apa aja / Anything (default), Santai / Chill, Deep talk, Curhat / Vent, Flirting. The same mood meets first; Anything meets everyone; after `mood.Patience` (10 s) of waiting, anyone. The pick is remembered on the device. The partner's mood isn't shown in the chat. When the search opens to anyone, a glass card on the search screen says so ("Yang mood Deep talk lagi sepi"), and a chat met that way says "Ketemu di luar mood Deep talk" under its start time, only to the person whose mood was widened (mockup approved and built 2026-12-14). Anything never widens | DECIDED |
| Country | Each user's country flag is shown, from Cloudflare's `CF-IPCountry` | DECIDED |
| Flags | Image assets for all countries (not hand-drawn shapes), from `flag-icons` (MIT), one file per country, loaded only when shown | DECIDED |
| Stranger reveal | **Symmetric photo unblur (Lv 1 → Lv 4)** (approved and built 2026-12-15): optional photo unlocked at Lv 2 (or in Contacts), no Google login needed (Google sign-in carries it across phones). Strictly symmetric on the server: you only see the partner's photo if both uploaded one; otherwise both stay `?`. Server strips EXIF and pre-blurs 256×256 JPEGs for Lv 1–3, sharp only at Lv 4 (`server/domain/photo/`, `handlers/photo/`, `models/photos.go`, `web/src/lib/photo/`). Tests: `e2e/photo.spec.ts` | DECIDED |
| Video calls | From Lv 4 in the stranger chat. Mockup "Lv 4 video call" approved by the owner 2026-12-14 ("build it") and built the same day; see "Lv 4 video call" below | DECIDED |
| Moderation and age | The "Safety and law" plan below, agreed by the owner, except PSE registration | DECIDED |
| Monetization | None for now | DECIDED |
| Analytics | Measure **all** of: time in chat, level reached, rejoin use (plus skips). Also **Cloudflare Web Analytics and Google Analytics**, tracking everything they can (owner, 2026-12-15); limits and the consent question below | DECIDED (how: PROPOSED below) |
| Platform | Mobile-first **web** (not a Play Store app at launch) | DECIDED |
| Language & pools | Bilingual **Indonesian / English**. Starts in the phone's language (first of the two in its preference list; English if neither). The top-bar language toggle is remembered on the device and **strictly separates matchmaking pools** (owner, 2026-12-16): `id` users only match `id` users and get Indonesian word lists; `en` (Global) users only match `en` users and get English word lists (`find{lang}`, `matchmaker.go`, `e2e/lang-pool.spec.ts`) | DECIDED |

### The 4 levels

| Lv | ID name | EN name | Unlocks |
|---|---|---|---|
| 1 | Orang asing | Strangers | Text chat, **reactions** (stickers parked, see below) |
| 2 | Kenalan | Acquaintances | Voice notes (+ save as contacts: PROPOSED) |
| 3 | Teman | Friends | Games together (Doodle Duel, Word Chain, Quiz Duel, Four in a Row, Wordle Duel, Ngobrol cards) + opt-in live voice during Adu games |
| 4 | Dekat | Close | Video call |

The code's copy of this table is `server/domain/level/level.go`; change both together.

### XP and level pacing (thresholds DECIDED, turn rules PROPOSED; tune both with analytics)

There is no reliable public data on how long stranger chats last (one vendor claims ~45 s on Omegle, unverified). So Lv 2 must arrive within a few minutes to hook people, and later levels must take real conversation.

- A **turn** counts when someone sends a message after the other person spoke since their last counted turn. Several messages in a row from one side count once.
- A turn counts only if the message has some substance (not a single character) and at most one turn per 3 seconds counts.
- Thresholds (turns from both people combined): **Lv 2 at 12** (~2–4 min), **Lv 3 at 40** (~10–15 min), **Lv 4 at 100** (~30–40 min). DECIDED 2026-12-13; the code's copy is `level.Thresholds`.
- XP is counted by the server from message metadata (who, when, length), which still works with end-to-end encryption.

### Voice notes (DECIDED: mockup approved 2026-12-13, built the same day)

- Unlock at Lv 2. Below that the mic stays locked; a tap shows "Voice note kebuka di Lv 2" for `duration.hint` (3 s).
- **Hold to record, like WhatsApp** (owner, 2026-12-15; it was tap to record). Mockup "Composer kayak WhatsApp" approved and built 2026-12-15:
  - The composer is one row: "+" (stranger chat only), the field, and one aqua button. Empty field: a mic. Typing: send.
  - Hold the mic to record, let go to send. Slide left past `size.slideCancel` (96 px) to throw it away; slide up past `size.slideLock` (72 px) to keep recording without holding, then the bin deletes it and the arrow sends it.
  - Holding send (with text typed) for `duration.hold` also records; the text stays. A short press sends the text.
  - A quick tap on the mic says "Tahan buat rekam voice note" ("Lepas buat kirim. Geser ke kiri buat batal.").
  - A keyboard can't hold: Enter on the mic records until the bin or send.
  - Gesture: `web/src/lib/chat/hold.svelte.ts`; held bar `voice/HoldBar.svelte`.
- No listen-back before sending.
- **One minute at most.** At 1:00 recording stops and waits for send or delete. Under a second is thrown away.
- Encrypted on the phone with the room key, like messages past `chat.Plain`. The bundle holds the audio type, the waveform (28 bars) and the audio, so the server sees only the size and the length.
- The server keeps voice notes **in memory only**, for resending after a reconnect, and drops them when the chat ends (a deploy, which ends chats today, drops them too). Past `chat.VoiceBudget` (4 MB per room) the oldest lose their audio and show "can't be played anymore".
- A voice note counts as one turn for XP, like a message.
- A browser that blocks the mic gets a sheet with three steps to allow it. A mic that's busy (another app, a call) or missing gets its own sheet.
  - The steps depend on who said no (`web/src/lib/components/allow.ts`): the browser, for this site (the icon left of the address, then allow), or the phone, for the whole browser (phone Settings, Apps, the browser, Permissions). The browser saying it would still ask, yet refusing, means the phone blocked it. The camera sheet of the video call does the same. Added 2026-12-14 after a tester got the sheet with no prompt ever shown.
- If the browser hasn't answered its mic prompt after `duration.micWait` (1.2 s), a tip says to allow it, and another press on the mic asks again (some browsers fold the prompt away). Letting go while the prompt is up records nothing once it's answered (`recorder.drop`).
- Known risk: the phone records what its browser can (WebM/Opus on Chrome and Firefox, MP4 on older Safari). A phone that can't play the other's format can't play that voice note. Not tested on real iPhones yet.

### Reactions (DECIDED: mockup approved 2026-12-13, built the same day)

- From Lv 1. Press and hold a message (or right-click) to open a glass picker with six: ❤️ 😂 😮 😢 🔥 👍. Keyboards get a hidden "React" button.
- **Every emoji** (owner, 2026-12-14; mockup approved the same day): a "+" at the end of the picker opens a sheet of every emoji, any of them allowed. Built the same day.
  - "Terakhir dipakai" (recently used) comes first: the last 8 picked from the sheet, kept on the phone (`localStorage`, `emoji-recent`). The six quick ones don't go in it.
  - Search by name, in Indonesian or English (Unicode CLDR names). Each word of the search must start a word of the name.
  - Seven tabs at the bottom jump to a group; stroke icons, not emoji.
  - Skin tones: only the default yellow for now.
  - Only emoji up to Unicode Emoji 14.0, so older phones don't show empty boxes.
  - The list is made at build time (`web/emoji.plugin.ts`, from the `unicode-emoji-json` and `cldr-annotations-full` dev packages) and loaded only when someone taps "+" (68 KB gzipped).
- The picker floats over the chat, above the message (below it when the header is in the way), and never moves the other messages. The rest of the chat dims while it's open.
- One reaction per person per message. Picking another replaces it; picking the same one takes it back.
- A badge under the bubble's inner corner shows both people's reactions; the same one from both shows as "😂 2". The message gets room for the badge plus a gap, so the next message never touches it.
- Always end-to-end encrypted, even on the first messages: the server never knows which emoji it is.
- Not a turn: reactions don't count for XP.
- Kept with the message in the room's memory, so they come back after a reconnect, a reload and a deploy. A message the room no longer remembers can't get one.
- Not counted in the daily stats.

### Swipe to reply (DECIDED: mockup approved 2026-12-14, built the same day)

- From Lv 1. Swipe their message to the right, and your own to the left, away from the side it sits on (owner, 2026-12-15; both went right until then). An arrow grows beside it, on the side it moves away from, and fills in once letting go would reply (`size.swipe`, 64 px), with a short buzz. Up and down stay the list's scroll.
- The message being replied to shows above the message field ("Bales orang asing"); × or Escape cancels it. Keyboards get a hidden "Bales" button by each message, like "React".
- A sent reply carries the quote on top inside its bubble, 2 lines at most; above a voice note's pill, since the pill has no room. A quoted voice note shows the mic and its length. Tapping a quote scrolls to the original and lights it up (`duration.flash`).
- Only the quoted message's number (`re`) goes to the server; each phone draws the quote from its own copy, so encrypted text stays encrypted. One the phone no longer has shows "Pesan ini udah nggak ada".
- A reply is a message like any other for XP.
- Known risk: on iPhone, a swipe that starts at the very left edge is Safari's back gesture, and one from the very right edge its forward gesture. Rejoin covers the back one; not tested on a real iPhone yet.

### Contacts and history

- "Save as contact" unlocks at **Lv 2** and needs both people to agree. DECIDED 2026-12-14.
- Login: **none needed** to save a contact. Without one, contacts are linked to the browser (the device cookie), like the anonymous ID today; clearing the browser or changing phones loses them, and the app says so. **Google sign-in is optional** and brings contacts and their chats to any phone or browser; contacts saved before signing in move into the account. DECIDED 2026-12-14 (owner: "if they want to not sign in that's fine, just know the risk"). Replaces the agent's passkey proposal.
  - Google is asked only for `openid` (no email or name); the account ID is stored hashed. Other people never see any of it. Built 2026-12-14.
  - Needs a Google Cloud OAuth client ID set up on an account the owner controls: `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET` in `server/.env`, redirect URL `<APP_URL>/auth/google/callback`. Without them the sign-in button is hidden and everything else works.
  - Signing out leaves the contacts in the account; the browser starts over with none.
- Mockup "Lv 2 save as contacts" on the canvas, approved by the owner 2026-12-14 ("yes build all three") and built the same day:
  - From Lv 2 "Kontak" in the composer's "+" asks (it was a person icon in the header until 2026-12-15); a sheet first says what saving means. The other gets a card with Simpan / Nggak dulu.
  - While it waits for an answer (yours or theirs), the card floats over the composer, so it can't scroll out of reach (owner, 2026-12-14: in the chat it scrolled away and people thought it was broken). Once saved it stays in the chat where it was asked, and "Kontak" in the "+" scrolls back to it.
  - One ask per chat. A no, or taking the ask back, closes it for that chat and tells nobody.
  - Once saved, each can name the other privately ("Kenalan dari Jepang" until then).
  - From then on the other person goes by that name, never "Orang asing": in the stranger chat's header, the call and game screens, and the reply bar ("Bales {name}"), also in the contact's chat. A new name shows at once. Fixed 2026-12-15.
  - A "Kontak" button on home (with the number of new messages) opens the list: name, last message, time, unread count, and the sign-in card under it.
  - A contact's chat has text, voice notes, reactions, replies, live online/offline presence (`TypePresence`), Lv 3 games (Adu & Ngobrol) and Lv 4 video calls (`server/realtime/contact_live.go`), and keeps leveling from where the stranger chat stopped. Its `+` tray shows Game (Lv 3+) and Video call (Lv 4+), refusing with an offline toast when the partner isn't online (`e2e/contact-live.spec.ts`, built 2026-12-15). Its ⋯ menu: rename, delete (for both, history too), block, report.
  - Contact chats skip end-to-end encryption.
  - **The stranger chat comes along** (owner, 2026-12-15; it used to start the history over). Once both saved, a phone hands the server the room key (`keep`), and the room opens and keeps what it still remembers, in order: text, voice notes whose audio it still has, replies and reactions. Every later message and reaction in that stranger chat goes in too. Kept messages count as read and don't count turns again. The save sheet, the request card and the encryption sheet say so. Built 2026-12-15.
    - Limit: the room remembers its last 200 messages (`chat.keep`), and voice audio only within `chat.VoiceBudget`; older ones aren't kept.
- History: **kept on the server, readable** (owner, 2026-12-14; chosen over stored encrypted). History works on any phone right away, with no key to carry over.
  - What it costs: the server can read every saved chat, so a leak or a legal request exposes them. Under UU PDP the app is responsible for protecting them, and the privacy policy must say so. The app can't call those chats end-to-end encrypted.
  - Stranger chats don't change: still end-to-end encrypted, still never saved.
  - Kept until either person deletes the contact (no time limit yet: PROPOSED to revisit with the privacy policy).
  - Not built yet: push notifications.

### Safety and law (DECIDED: the agent's proposal, agreed by the owner 2026-12-13; not legal advice)

Indonesia's PP 17/2025 ("PP Tunas") and Permenkomdigi 9/2026 class any service where children can talk to strangers as **high risk**. Under 16 may not use high-risk services; 16–17 need parental consent. So:

1. **18+ only.** That avoids building parental-consent flows.
2. **Age gate, one tap:** before the first match, "Saya 18+ dan setuju aturan" / "I'm 18+ and agree to the rules". Asked on the first tap of "Mulai ngobrol", with four short rules, and remembered on the device (`localStorage`). If Komdigi later requires stronger checks, revisit. Built 2026-12-13.
3. **PSE registration: not doing it for now** (owner's call). Known risk: under Permenkominfo 5/2020, Komdigi can block an unregistered service in Indonesia. Revisit if the app takes off or a notice arrives; registering then is possible.
4. **Privacy policy** under UU PDP: anonymous device ID, no stranger chat content stored, saved contacts' chats stored readable on the server (including the stranger chat they saved each other in), EXIF-stripped blurred photos & unrecorded calls, what reports keep and for how long, and analytics opt-in. Mockup approved and built at `/privacy` 2026-12-16 (`web/src/screens/Privacy.svelte`, `e2e/privacy.spec.ts`).
5. **Before encryption starts** (first 6 messages, `chat.Plain`), the server holds back links, phone numbers, `@usernames` and "m or f" / ASL (`server/domain/safety/filter.go`, returns `error{reason: filtered}`). Built 2026-12-13.
6. **Report:** from the chat's ⋯ menu, then one tap on a reason (spam, abuse, sexual, minor, other). A report also blocks. The server keeps the reporter and reported device, the reason, the chat's first 6 messages (`chat.Plain`, the ones before encryption) and the time, for 30 days. Encrypted messages can't be seen; that's the accepted trade-off. Built 2026-12-13.
7. **Auto-ban:** 3 reports from different devices within 24 h bans the device for 30 days.
8. **Block:** from the ⋯ menu, no second confirmation. It ends the chat; those two devices are never matched again.
   - Block and report also work after the chat ended, until the person looks for someone new.
   - The other person only ever sees the normal ending ("Orang asingnya udah selesai ngobrol"), never that they were blocked or reported.
   - A banned device sees when its ban ends when it taps "Mulai ngobrol".
   - The database stores device IDs hashed (SHA-256), never the raw ID the cookie carries. A daily task deletes old reports and ended bans; blocks stay. Rules: `server/domain/safety`; storage: `server/models/safety.go`.
9. **Bots:** Cloudflare Turnstile, invisible mode, once a day for a new device.

### Analytics (DECIDED: built 2026-12-13)

- Server-side daily counters only, never content and never who. One row per counter per day in `daily_stats`, by the day in Western Indonesia Time (UTC+7).
- What's counted:
  - chats started and ended, and their total length (for the average)
  - how long they lasted: under 1 min, 1–5, 5–15, 15–40, over 40
  - the level each chat ended at
  - quick skips: leaving within 30 seconds (`stats.QuickSkip`)
  - rejoins: seats held, people who came back, people who didn't
  - blocks, reports and voice notes sent
  - rooms carried over a deploy, and rooms picked up again
- Names: `server/domain/stats`. The hub keeps counts in memory and writes them every minute and at shutdown (`models.Stats`).
- Read them on the admin dashboard (§2 "Admin dashboard"), or on the server with `./app stats` (`--days 30` for more).
- Per-device counts aren't kept. Bans have their own table.
- **Cloudflare Web Analytics and Google Analytics 4** (owner, 2026-12-15: "track semua yang bisa di track"). GA is built (2026-12-15) and stays off until `GA_MEASUREMENT_ID` is set in `server/.env` (a measurement ID from a Google account the owner controls; `/online` hands it to phones). Cloudflare Web Analytics needs no code: turn it on in Cloudflare once the domain is there.
  - Phone side: `web/src/lib/analytics/`. `events.ts` turns what goes over the socket into GA events, so every event lives in one file; `ga.ts` loads gtag only after a yes, with Google signals and ad features off.
  - GA gets what it collects by itself (country, device, browser, referrer, time on page) plus app events: each screen as a page view, search start (mood), widened, cancel and how long, match (wait), rejoin, partner away and back, messages and voice notes sent (stranger or contact, reply or not, voice length), reactions, level up, chat end (reason, level, length), leave, contacts asked, saved, renamed and deleted, games (invite, accept, start, over with the result, rematch, quit), video calls (ask, yes, no, live, end with length), report (reason) and block, banned. User properties: language, theme, signed in. Built 2026-12-15.
  - Never sent to GA: message text, emoji, contact names, drawings, game answers, device IDs, the Google account, anything from a contact's chat. Stranger chats are end-to-end encrypted, and this keeps the promise that chats are anonymous. PROPOSED.
  - **Asked first** (owner, 2026-12-15): GA runs only after a yes on a small banner on home ("Boleh kami hitung pemakaian?", Nggak / Boleh, same size); a no keeps it off, and nothing from Google loads before an answer. The answer stays on the phone (`localStorage`, `analytics`). "Privasi" in home's fine print opens a sheet with a switch; turning it off stops GA and deletes its cookies. Cloudflare and the server's own counts set no cookie and run either way. Mockup "Izin analytics" approved and built 2026-12-15. Tests: `e2e/analytics.spec.ts`.

### Admin dashboard (DECIDED: mockups approved and built 2026-12-15)

- The owner's dashboard at `/admin`, for a computer first and usable on a phone. Mockups "Admin" (Angka, Report, Ban, Masuk) and "AdminChats" on the canvas; the owner: "kasi admin power untuk upgrade level/exp", then "Ya, bikin".
- **Getting in** differs from the mockup's "Masuk" (Google only), because Google sign-in isn't set up yet:
  - `./app admin:link` prints a one-time link `<APP_URL>/admin/claim/<code>`. It works once, within 10 minutes (`models.LinkFor`).
  - Opening it makes that browser's owner an admin: the Google account if signed in, otherwise the device. Signing in later moves it to the account.
  - `./app admin:clear` removes every admin.
  - Everyone else gets "not found" from `/admin/api/*`, and `/admin` sends them home, so the dashboard isn't advertised.
- Pages (`#angka`, `#chat`, `#report`, `#ban`):
  - **Angka**: the daily counts of the last 7, 30 or 90 days: online now, chats today and yesterday, average chat length, quick skips, chats per day, chat length, last level, games played, the rest. Refreshes every minute.
  - **Chat**: chats running now, the admin's own first ("Kamu"): how long, level, turns, the two moods, the two devices as 8-character codes. Never what was said.
    - The admin can move a chat to the start of any level, or add 1, 10 or 50 turns (`Hub.SetTurns`, at most `realtime.MaxAdminTurns`). Both phones see it like real turns (the `xp` message with its milestone).
    - Going down closes what the lower level doesn't allow: a game in progress or asked, and a video call.
  - **Report**: unchecked reports first (or all), with how many different people reported that device in 24 h, its earlier reports and the first 6 messages. "Ban 30 hari" bans the device (`source` admin) and closes its open reports; "Abaikan" closes one.
  - **Ban**: bans still running, automatic or by the admin, with "Lepas ban". Lifting keeps blocks.
- Devices show only as the first 8 characters of their hash. The admin never sees chat content past the reported first 6 messages, or who anyone is.
- Server: `handlers/admin`, `realtime/admin.go`, `models/admins.go`, `admin_safety.go`, `admin_bans.go`; tables `admins`, `admin_links`; `reports.status` and `bans.source`, `bans.reason`. Rooms now keep each person's mood (also over a deploy) for the Chat page. Phone side: `web/src/lib/admin/`, `screens/Admin.svelte` (loaded only on `/admin`, with no socket). Tests: `tests/feature/admin_test.go`, `realtime/admin_test.go`, `e2e/admin.spec.ts`.

### Lv 3 games (DECIDED: "Lv 3 game mode" and "Past Lv 4, reacting in games, new games" mockups approved and built 2026-12-14)

- Owner, 2026-12-14: game names stay **English**; **no truth or dare** (in a stranger chat, dares push toward sharing photos or socials). Games must feel like a real product, like Hago, not a chat feature.
- The first mockup ("Lv 3 games": game cards in the chat) was too light; "Lv 3 game mode" replaces its list.
- "Game" in the composer's "+", from Lv 3. Below that it's dimmed ("Kebuka di Lv 3") and a tap says "Game kebuka di Lv 3". It opens "Main bareng": the score between the two ("Skor kalian"), then each game with its own score.
- **Adu**: real-time 1v1 games, full screen.
  - **Doodle Duel**: 4 rounds of 60 s, taking turns to draw (the one who asked first). The drawer sees the word; the guesser sees "_" per letter, and the first letter at half time.
    - A guess in Indonesian, English or another name of the word counts. A right guess gets 20 points plus a point per second left; the drawer gets half. A guess one or two letters off shows "hampir".
    - **Every message the guesser types is a guess** (owner, 2026-12-14: guessers took the field for the chat and couldn't talk). A right one stays hidden; one that misses also goes in the chat as a normal message (encrypted like any other), so the guesser can talk. The server answers each guess `right` or `missed` (`game{reason}`), and the guesser's phone posts the missed one.
    - Four inks, undo and clear. Between rounds the word shows for 4 s.
  - **Word Chain**: Indonesian (ID pool) or English (Global EN pool) word chain. The next word starts with the last letter of the one before; 3 letters at least, no repeats, and it must be in that pool's dictionary: 40,695 Indonesian words (`kata.txt`, `hunspell-id` LGPL-3.0) or 100,096 English words (`words_en.txt`, LibreOffice SCOWL `en_US` + `en_GB` with regular inflections, `LICENSE-words-en.txt`, added 2026-12-16).
    - A one-time "How to play" intro sheet (`ChainIntro.svelte`, `localStorage` `sl.chain.intro`) opens before the first match, reopenable via `?` in `GameBar`, showing Indonesian or English examples/copy per language. Built 2026-12-15, bilingual 2026-12-16.
    - A refused word says why and the turn goes on. Running out of time loses a life and passes the turn.
    - 10 s a turn, down to 5 s as the chain grows. 3 lives each. A chain of 80 ends the game: most lives wins.
    - Tapping the other person's word opens the 6 quick reactions (`game{act: react}`, encrypted with the room key in stranger chats); a badge sits on the word and floats up in a short burst on their phone. Not a turn. Built 2026-12-14.
  - **Quiz Duel**: 7 questions, 10 s each, same question for both. Faster right answer scores more (up to 100 + 20 per second left). About 150 bilingual general-knowledge questions written for the app (`server/domain/game/quiz_q1.go`, `quiz_q2.go`), nothing about either person. Built 2026-12-14.
  - **Four in a Row**: 7×6 board, 20 s a move, 4 in a row wins (full board ties). Both players can chat from the dock while playing. Built 2026-12-14.
  - **Wordle Duel**: 1v1 5-letter word race in the room's language — 1,912 curated Indonesian answers (`wordle_words.go`, validated against `kata.txt`) for ID rooms, or 1,191 curated everyday English answers (`wordle_words_en.go`, validated against `words_en.txt`) for Global EN rooms (added 2026-12-16). 6 tries, 90 s clock. Duplicate-safe scoring; opponent sees only your color progress grid, never letters; first to solve wins. QWERTY keyboard with `⌫` on row 3 and a dedicated 1-row 2-col Clear / Enter bar below (`WordleKeys.svelte`), plus a separate minimizable floating chat drawer (`MiniChat.svelte`) with unread preview pill. Approved and built 2026-12-15 (`e2e/wordle.spec.ts`).
  - **Live voice during Adu games**: opt-in audio-only WebRTC from Lv 3 during any active Adu match (`call{act: 'voice'}`, `Call.Audio`), toggled from `GameBar` (`GameVoice.svelte`, `GameVoiceAsk.svelte`), with green speaking rings in `Players.svelte`, reusing `Peer` + TURN relay without opening the full-screen video call. Approved and built 2026-12-15 (`e2e/four.spec.ts`, `call_test.go`).
- **Ngobrol**: cards in the chat, no clock, no winner. Built 2026-12-14 ("bikin Ngobrol cards juga").
  - **Same Question**: 5 rounds, each a question a little deeper than the last (`server/domain/game/talk_lines.go`, written for the app; none asks for a name, place, photo or account). The message field answers it ("Jawab Same Question" above it; × goes back to chatting, "Jawab" on the card comes back). Both answers open at once; "Lanjut" needs both, "Udahan" ends it. Each finished round stays in the chat where it was asked.
  - **This or That**: 5 quick picks between two things (about 120 pairs, written for the app; `talk_lines.go`, `talk_pairs.go`). The card shows which rounds matched ("Sama" / "Beda"), then "4 / 5 pilihan kalian sama" and "Main lagi", which asks again.
  - **Two Truths and a Lie**: the asker writes three things and marks the lie, in a sheet that says not to write names, places or accounts. The other taps once; then they write ("Gantian kamu yang nulis"). The writing sheet isn't in the mockup.
  - **Rate It**: 5 rounds, rate a thing 1–10; both numbers open together. About 60 bilingual things written for the app (`server/domain/game/talk_rate.go`). Built 2026-12-14.
  - **Reacting and replying to answers** (built 2026-12-14): each revealed answer (Same Question answers, This or That rounds, Two Truths lines once the lie is out, Rate It rounds) gets a unique negative room ref (`-1, -2, …`), so it takes encrypted reactions and swipe-to-reply (quoting "Jawaban dia" / "Jawaban kamu") just like chat messages.
  - Typed answers and lines are end-to-end encrypted with the room key: the server keeps them for the round and can't read them. Picks, ratings, which line is the lie and the guess are readable, so the server can run the game.
  - One game at a time: while a Ngobrol game is on, the game sheet says to finish it first.
  - Not kept over a deploy, like a game in progress.
- The other is asked first (a card in the chat: Main / Nggak dulu; the asker can take it back). Then a versus screen with the score, 3-2-1, the game.
- The chat goes on during it: messages pop over the game, theirs on the left and your own on the right (owner, 2026-12-15: they couldn't see their own), and the drawer and whoever's waiting for their turn type chat messages in the game's field. On the result screen they pop above the buttons. The top arrow goes back to the chat; a card there goes back to the game or stops it. Stopping counts as a loss. Not in the mockup; added so a 4-minute game can end.
- After: the winner, the points, the score with "+1" and a winning streak. Rematch needs both; the result stays in the chat as a card with its own rematch button.
- The score lasts the chat and survives a deploy; a game in progress doesn't (it's dropped at a deploy). Not carried over to contacts yet.
- No coins, no shop, no public rooms. Game moves don't count as turns for XP. Moves and drawings are readable by the server so it can judge.
- Word lists: about 300 things to draw (`server/domain/game/words.go`, `words_more.go`), about 90 Same Question questions (`talk_lines.go`, `talk_more.go`), 40,695 Indonesian words (`kata.txt`, `hunspell-id` LGPL-3.0) + 100,096 English words (`words_en.txt`, LibreOffice SCOWL `en_US` + `en_GB`) for Word Chain & Wordle validation, and 1,912 Indonesian (`wordle_words.go`) + 1,191 English (`wordle_words_en.go`) curated 5-letter Wordle answers.
- Counted daily: games started, per game (`games_doodle`, `games_chain`, `games_quiz`, `games_four`, `games_wordle`, `games_same`, `games_thisor`, `games_truths`, `games_rate`).
- Games also work in saved contacts' chats while both are online (`server/realtime/contact_live.go`). Built 2026-12-15.

### Lv 4 video call (DECIDED: mockup approved 2026-12-14, built the same day)

- "Video call" in the composer's "+" (a camera button in the header until 2026-12-15). Below Lv 4 it's dimmed ("Kebuka di Lv 4"); a tap says "Video call kebuka di Lv 4" over the composer. Past Lv 4 the turn count keeps climbing every 50 turns (§2 "Level visibility").
- The button opens a sheet first (you check your camera first; their video starts blurred; nothing is recorded), then "Ajak video call".
  - The sheet's third line in the mockup said the video doesn't go through our server. That's not true when the relay is used, so it says "Videonya nggak direkam di mana pun" instead.
- The other gets a card in the chat (Angkat / Nggak dulu) and a short buzz on Android. A no, or 30 s without an answer (`call.RingFor`), ends it quietly.
- While it rings the asker sees their own camera full screen, mirrored ("Ini yang nanti dia liat."), with mic, camera, flip and cancel.
- In the call: their video full screen, **blurred until you tap "Liat videonya"**, each side for itself; they never know. Your own camera small in the corner.
  - Controls: mic, camera, flip, write a message, hang up. Their messages pop over the video ("Pesan dari dia").
  - The down arrow goes back to the chat; an aqua bar "Lagi video call" with the time and "Balik" stays under the header.
  - ⋯ puts the call away and opens the chat's report and block sheet.
- A finished call stays in the chat as a card: its length, and "Telepon lagi" on the last one.
- A browser that blocks the camera gets a sheet with three steps, and "Masuk tanpa kamera" (mic only, or just watching).
- The call belongs to the stranger chat: ending the chat ends it. A dropped or reloaded phone comes back into the call during the 5-minute hold. A deploy keeps it (the video goes phone to phone, so it doesn't even blink).
- Nothing is recorded. Reports can't include video. A call isn't a turn. Counted daily: `calls` and `call_seconds`.
- Not built: dropping to voice only on a bad connection (the mockup's idea); a failed connection just reconnects. Video calls with saved contacts are built (2026-12-15, while both are online). **Safety cap: 6 hours** (`call.MaxDuration`, owner 2026-12-16) — silent server hangup so forgotten/asleep calls don't hold TURN relay bandwidth indefinitely.
- Known risks: not tested on a real iPhone or between two mobile networks yet. The relay shows the VPS's real IP to phones that use it (Cloudflare doesn't carry UDP), and it has no TCP or TLS fallback, so a network that blocks UDP can't connect through it.

### Parked ideas (do NOT build unless the owner revives them)

- **AI reply helper**: a "+" next to the input that suggests a reply that fits the topic. Deferred by the owner.
- **Confession wall / "manfess"**: too far from the core idea.
- **Stickers**: parked by the owner on 2026-12-13, after the mockup ("Lv 1 stickers and reactions" on the canvas). The mockup's idea, if they come back: a fixed set of text stickers drawn by the app, sent as a name, not images people upload (an anonymous stranger chat would get explicit "stickers"). Reactions from the same mockup were approved and built (§2).


## 3. Design decisions

| Topic | Decision | Status |
|---|---|---|
| Layout | Follows twostrangers' home structure: floating chips at top, huge wordmark, a hero visual, short pitch, big pill CTA, fine print, then the mood row, then a level card. Copy the structure, never their logo, colors or flags artwork | DECIDED |
| Theme | **Dark and light**, brought back by the owner on 2026-12-13. The phone's own setting picks one (`prefers-color-scheme`). No theme button | DECIDED |
| Design language | Material 3 (expressive shapes, tonal surfaces) + Apple Liquid Glass | DECIDED |
| Glass usage | Glass **only for floating UI** (top chips, sheets, bars). Content surfaces (cards, bubbles) are solid, for legibility | DECIDED |
| Glass legibility | Glass must be thick enough to read: ~78–80% opaque fill, strong blur + saturate, bright 1px top edge, plus a "scroll edge" fade behind floating bars so content dims before it slides under | DECIDED |
| Accent | **Aqua Splash, Pantone 14-4812 ≈ `#85CED1`**. Text/icons on accent use `#0B3437` | DECIDED |
| Fonts | Same as twostrangers: **Familjen Grotesk** (Google Fonts, OFL) for headings, wordmark, CTA and numbers; **system UI font** (`system-ui, -apple-system, "Segoe UI", Roboto, sans-serif`) for everything else. Max weight 700 | DECIDED |
| Hero visual | **Level staircase**: 4 rising steps with the unlock icon and "Lv N" on each; you and the stranger stand on step 1 (filled aqua); higher steps are muted/locked; an animated dotted arrow climbs to a heart above step 4 | DECIDED |
| Avatars | You: aqua circle with person icon + your flag badge (bottom-right). Stranger: "?" circle + their flag badge | DECIDED |
| Stranger flag | On the home screen it cycles to a random flag every ~1.6 s, using the flag image assets | DECIDED |
| Header | Online count chip on the **left**, language (and any other) buttons on the **right** | DECIDED |
| Keyboard | When the keyboard opens, the chat fits the part of the screen still visible: the header stays and the list still scrolls to the top. Android resizes the page (`interactive-widget=resizes-content` in `index.html`); iOS Safari doesn't, so the chat follows `visualViewport` (`web/src/lib/chat/visible.ts`). The newest message stays in view | DECIDED |
| Motion | Subtle, purposeful (marching dots, arrowhead nudge). Sheets, the composer and the chat's bottom bar slide up; the header slides down; screens fade in; messages and cards rise in from their tail corner; the reaction picker and badges pop with a slight overshoot (`easing.spring`); the level bar unfolds. The transitions live in `web/src/lib/motion.ts` and use the motion tokens. Always respect `prefers-reduced-motion` | DECIDED (owner asked for animations 2026-12-13) |
| Wordmark & logo | "stranger / level" (2 lines) paired with the **Geometric SL Monogram** emblem (Option D, owner 2026-12-16): continuous S→L stroke + spark dot in `#0B3437` on Aqua Splash `#85CED1` (`Logo.svelte`, `favicon.svg`, `favicon.ico`, `icon-192/512.png`, `apple-touch-icon.png`, `og.png`, `manifest.webmanifest`) | DECIDED |
| Home | As the "Main" mockup (owner, 2026-12-15: the app had drifted from it): the aqua glow in the corner, the scroll edge under the chips, wordmark, staircase, pitch, CTA with an arrow, moods, fine print, then the level journey card with the XP note. The mockup's FAQ and privacy links wait for those pages. Built 2026-12-15 (`web/src/lib/home/`) | DECIDED |
| Desktop width | The app's column is up to 720 px (`layout.maxWidth`; it was 480), centered. Phones fill it as before (owner, 2026-12-15) | DECIDED |
| Composer | Like WhatsApp (owner, 2026-12-15: "too cramped"): "+", the field, one button that sends or, held, records. The stranger chat's "+" opens a glass tray of three: Game (Lv 3), Kontak (Lv 2), Video call (Lv 4), each dimmed with the level it opens at until then. The header keeps the name, level and ⋯. Built 2026-12-15 (`web/src/lib/chat/Composer.svelte`, `Tray.svelte`) | DECIDED |
| Voice note bubble | A pill (`radius.xl`, 28) with no tail corner, so the 44px play button sits concentric at `layout.voiceInset` (6). Play button, waveform, time. Mine: aqua with a dark button. Sending: a spinning ring on the button | DECIDED |
| Chat opening line | The time the chat started ("21.42"). Older chats (only once history exists): the day ("Kemarin", "Senin"), then the date past a week | DECIDED (day and date: PROPOSED) |

### Design tokens

The values (colors, spacing, radii, type, motion, glass) live in `web/src/design/tokens/`, which is the source of truth; see §6 for how to use them. Key colors, dark: background `#0E1718`, text `#E9F4F4`, muted `#A3BAB9` (passes 4.5:1 on the background), accent Aqua Splash `#85CED1` with `#0B3437` on it. Light mode overrides only what differs, in `tokens/theme.ts`: background `#F2F7F7`, text `#0E1718`, muted `#4E6566` (5.8:1). Aqua stays the fill in both; where aqua is text, an icon or an outline, use `accentText` (`#1D6A6E` in light, 5.8:1), never `accent`.

### Current copy (home)

- Pitch ID: "Chat anonim sama orang random, tapi nggak cuma chat. Makin lama, kebuka voice note, game, sampe video call." (the owner's wording: keep "Makin lama")
- Pitch EN: "Chat anonymously with a random person, but it's not just chat. Hit it off and unlock voice notes, games, even video calls."
- CTA: "Mulai ngobrol" / "Start chatting"
- XP note: "XP cuma naik kalau dua-duanya ikut ngobrol." / "XP only grows when you both keep talking."

Copy rule: casual Jakarta Indonesian (gue/lu-adjacent but uses "kamu"), short and natural. The pitch must make the difference from twostrangers obvious within one sentence.

## 4. Design rules (always)

1. **Concentric corner radii**: when a rounded element sits inside another, `inner radius = outer radius − gap`. If the inner element is a pill (radius fixed by its height), change the inset instead: `inset = outer radius − inner radius`. Example: the phone frame is 44px and header chips are 44px-tall pills (radius 22), so chips sit **22px** from the edges. Check this on every rounded design.
2. **Scrolling flex columns**: every direct child of a scrolling flex column must have `flex-shrink: 0`. Otherwise items (SVGs, buttons) get squashed or collapse to 0 height when content overflows. This bit us twice.
3. Touch targets ≥ 44px. Text contrast ≥ 4.5:1 (3:1 for ≥ 24px).
4. Real `<button>`/`<a>`/`<input>` with labels; `aria-label` on icon-only buttons; decorative SVG `aria-hidden`.
5. Optical alignment over math: account for built-in whitespace in icons when balancing padding (e.g. arrow icons carry ~4px each side).
6. No emoji as icons; inline stroke SVG icons.
7. Spacing rhythm on home: 24px between blocks (`layout.block`), 32px between sections (`layout.section`), side margin 22px (`layout.gutter`).
8. **Mockup before code.** Before building a screen (or changing one a lot), add a mockup of it to the design canvas (link at the top), then **stop and ask the owner for explicit permission to continue**. The owner reviews every mockup before it's sliced. Until they say yes, no code for that feature at all: no Svelte, and no server work either.
9. **One idea per line.** Never cram several facts into one line with a dot (·), pipe or slash between them ("Indonesia · online", "Lv 1 · 6 turns"). Show one thing, or give each its own element (a badge, its own line). Copy follows the same rule.

## 5. Architecture

**Stack: DECIDED** on 2026-12-13. The two risky assumptions were proven by a spike the same day (see below).

> **Laravel Go is not PHP Laravel.** It's Laravel's Go framework (beta, `go.laravel.com`), a set of conventions in Go. Don't apply PHP-Laravel habits (Reverb, Echo, Laravel Cloud, request-only thinking). Read its real docs: `server/.agents/skills/writing-laravel-go-apps` shows where, or [laravel/go-framework](https://github.com/laravel/go-framework) `docs/` (laravel.com blocks automated fetches).

| Layer | Choice | Status |
|---|---|---|
| Repo | **Monorepo**: `server/` (Go), `web/` (Svelte), `deploy/`, `scripts/` | DECIDED |
| Backend | **Laravel Go** v0.3, one binary. Pinned; it's 0.x and ships breaking changes | DECIDED |
| Realtime | **Built into the same binary** (`server/realtime`). No Reverb, no Redis, no outside service | DECIDED |
| Frontend | **Svelte 5 + Vite + TypeScript, as a single-page app** in `web/`, built into `server/public/`. Not Inertia: the monorepo keeps the frontend its own package, and the chat is client-state anyway | DECIDED by the agent while building the monorepo; owner may revert |
| Design system | Every design value lives once in `web/src/design/tokens/` (see §6) | DECIDED |
| Database | **SQLite** (pure Go driver) | DECIDED |
| Hosting | **One VPS from Sumopod**. One point of failure accepted for now | DECIDED |
| In front | **Cloudflare** free plan: TLS, DDoS protection, hides the VPS IP, `CF-IPCountry`, Turnstile | DECIDED |
| Deploys | **No downtime**: two copies only during a deploy, switched by **Caddy as a separate service** (never embedded: it must outlive app restarts) | DECIDED |
| Backups | **None for now.** Losing the VPS disk loses bans and reports; accepted | DECIDED |
| Video relay | **`pion/turn` embedded** in the same binary (`server/relay`), only when phones can't connect directly. Built 2026-12-14 | DECIDED |
| End-to-end encryption | Web Crypto: ECDH P-256 key exchange on room entry, HKDF-SHA-256 key derived with the room ID, AES-256-GCM per message after the first `chat.Plain` (6) plaintext messages (built 2026-12-13). Voice notes are encrypted the same way, as one bundle, and so are reactions, from the first message (built 2026-12-13); game moves and level events stay readable by the server | DECIDED |
| Analytics | Server-side counters in SQLite (§2), built. Cloudflare Web Analytics and Google Analytics 4 (owner, 2026-12-15), not built: they need the domain | DECIDED |

### Clean architecture, in Laravel Go's layout

Dependencies point inward only:

```
domain/      rules: levels, XP, matching, room state. Pure Go. Imports nothing
             from go.laravel.com or other app packages (scripts/check-go.sh enforces it)
realtime/    WebSocket transport: hub, connections, rooms as goroutines. Uses domain/,
             knows nothing about Laravel or HTTP routing
handlers/    HTTP edge (Laravel handlers + middleware), one package per feature.
             handlers/socket authenticates a phone, then hands it to the hub
models/      persistence (Laravel models), added when the first table is needed
services/    the composition root: builds the hub etc. once (services.New)
bootstrap/   Laravel options: routes, middleware, ticks, drivers
```

Follow Laravel Go's own guidance on top: lean resource handlers, no speculative repositories or wrapper interfaces. An interface exists only where `domain/` needs something from outside (e.g. a clock).

### Realtime design

```
phone ──WS /ws──▶ conn (one per phone: reader + writer goroutine)
                    ▼
                 Hub (service: who's online, which phone is in which room)
                  ├─▶ Matchmaker goroutine (pairs two people)
                  └─▶ Room goroutine (one per chat, owns all of its state)
```

- `routes/web.go` mounts `GET /ws` → `handlers/socket.Connect`, which reads the encrypted device cookie and calls `web.WrapHandler` to hand the raw connection to `hub.Serve`.
- One socket per phone carries matching, chat, games and call signaling. One socket per **device**, too: a second tab replaces the first, which gets close code **4001** and shows "open in another tab" instead of reconnecting.
- Each room is one goroutine that owns its state: no locks. Message → check (rate limit, size, level allows it) → XP → send to both.
- Each conn has a 64-message send queue; a phone that can't keep up is dropped and reconnects. Pings every 25 s (Cloudflare drops sockets idle for 100 s).
- No lost messages: room messages carry sequence numbers; on reconnect the phone sends the last one it saw and the room resends the rest. The phone queues what it typed while offline.
- XP messages carry `start` (where this level began), `next` (where the next one begins) and a `milestone` (`half` or `level`) when one was just reached. The server sends `xp` only for a counted turn, so each one is a "+1" on the phone (`score.earn`); the milestone hint stays for `duration.milestone` (4 s).
- Rejoin: a dropped person is marked away and the partner is held for 5 minutes. With end-to-end encryption, each room has a random `room` ID and the keypair lives in `localStorage` (`web/src/lib/chat/e2e.ts`) so a reload, or a closed tab opened again within the 5 minutes, still decrypts replayed messages. It's removed when the chat ends or the next one starts. (It was `sessionStorage` until 2026-12-14, which a closed tab wipes: the rejoined chat showed only unreadable messages.)
- End-to-end encryption: both phones share a P-256 public key via `key` on room entry (partner's key is also sent in `room` on rejoin). Messages 1–6 (`chat.Plain`) are plaintext (kept for reports); message 7+ sends `{cipher, iv, len}` (AES-256-GCM with the room ID as AAD). Plaintext past `chat.Plain` gets `error{reason: encrypt}` so the client transparently encrypts and resends. Encrypted messages never enter `log.First()`.
- Frontend side: `web/src/lib/realtime/socket.svelte.ts`. Close code **1012** means "the server is restarting": reconnect immediately.
- Matching: `find{mood}` (empty is any); the matchmaker (`server/realtime/matchmaker.go`) seats the same mood first, then anyone once one of the two has waited `mood.Patience`. Rules: `server/domain/mood`. Phone side: `web/src/lib/mood/`.
- Message types: `server/realtime/protocol.go` and `web/src/lib/realtime/protocol.ts` mirror each other. Change both together.
- Replies: `say` and `voice` may carry `re`, the seq of an earlier message (`chat.ValidReply`); `msg` carries it back. Phone side: `web/src/lib/reply/`.
- Mood fallback: once someone's patience runs out and they're still waiting, the matchmaker sends `waiting{wide: true}`; `room{wide: true}` tells each person who met outside their mood (`mood.Widened`, kept in a saved room too).
- Voice notes: `voice{id, cipher, iv, ms}` from Lv 2 (`server/realtime/room_voice.go`); both phones get `msg` with `ms` set. A frame may be up to 600 KB (`maxRead`) for them; `chat.ValidVoice` checks 1–62 s and at most 400 KB. Phone side: `web/src/lib/voice/` (recorder, player, bundle, UI).
- Reactions: `react{seq, cipher, iv}` (both empty takes it back), at most 64 bytes of plaintext (`chat.MaxReactBytes`; the longest emoji is ~35), once keys are shared (`server/realtime/room_react.go`). Both phones get `react{seq, from, cipher, iv}`; `msg` carries `reacts` on replay, and `resume` resends the reactions on messages the phone already has. Phone side: `web/src/lib/reactions/`.
- Block and report: `block` and `report{reason}` end the chat with `ended{reason: blocked|reported}` for the sender and `ended{reason: left}` for the partner. `find` from a banned device gets `banned{until}`. The hub reaches the database only through the `realtime.Safety` interface (`models.Safety`; tests use memory).
- Games (`server/realtime/room_game.go`, `room_ink.go`, `game_view.go`; rules `server/domain/game`):
  - `game{act}` from a phone: `invite` (with `game`: `doodle` or `chain`), `yes`, `no`, `cancel`, `quit`, `rematch`, `guess` and `word` (with `text`). Only from Lv 3 (`level.Games`), in a stranger chat.
  - Each phone gets `game{play}`, its own view: phase (`asked`, `versus`, `play`, `pause`, `over`), ms left, points, wins, lives, the chain, the guesses. Only the drawer's view has the word while drawing. A refused word comes back with `reason`.
  - The room runs the match with its own timer (next to the rejoin timer in `room.loop`).
  - `ink{ink}` carries the drawing: points on a 0–1000 square, sent every 50 ms. Only the drawer may send it, at most 40 a second; the room passes it to the guesser and keeps the round's drawing, which comes back as `ink{inks}` after a reconnect, with the game.
  - Phone side: `web/src/lib/games/`.
  - Ngobrol (`room_talk.go`, `talk_view.go`; rules `server/domain/game/talk*.go`): the same `invite` with `game` `same`, `thisor` or `truths`, then no versus. Moves: `answer` and `write` (with `cipher`, `iv`; `write` has the lie in `opt`), `choose` and `lie` (with `opt`), `next`, `swap`, `stop`. The view's phase is `talk` (or `over`), with `talk`: the round, `after` (the card sits under that message), the sealed answers (theirs only once both answered), picks, past rounds, the lines and, once guessed or to the writer, the lie. Phone side: `web/src/lib/ngobrol/`.
- Contacts (`server/realtime/contacts.go`, `contact_receive.go`, `room_offer.go`; storage `server/models/contacts*.go`; rules `server/domain/contact`):
  - Owner: each device has a "who", `d:` + its hashed ID, or `g:` + the hashed Google account once signed in (`logins` table). Contacts belong to the who, so signing in moves them into the account.
  - Saving: `save` / `unsave` in a stranger room from Lv 2. Once saved, each phone sends `keep{key}`, the room's AES key; the room checks it opens the chat, then carries the chat into `contact_messages` (`room_keep.go`, `Contacts.Carry`, `chat.Open`). The key and what was kept go over a deploy with the room. Both get `offer{offer, contact, after}` (`asked`, `request`, `closed`, `saved`); `room` carries it on rejoin, and a deploy carries it over (`contact.SavedOffer`). `after` is the last message when it was first asked: the card stays there and later messages go under it. Saving carries the room's turns over.
  - The list: `contacts` (sent on every socket open) answers `contacts{contacts}` with name, country, level, last message and unread count.
  - A contact's chat: `say`, `voice`, `react` with `contact` set, not encrypted. `history{contact, before}` pages back 50 at a time; `read{contact, seq}`, `rename{contact, name}`, `forget{contact}`, and `block` / `report` with `contact`. Both phones get `forgot` when it's deleted.
  - A contact's voice note goes up as `audio` (the packed bundle, base64) and comes down by HTTP: `GET /voice/{seq}`, only for its two owners.
  - Google sign-in: `/auth/google/redirect` and `/auth/google/callback` (`handlers/account`, Laravel Go `auth/social`, provider in `bootstrap/google.go`). `hello{signed}` says whether the device is signed in; `/online` says whether sign-in is set up; `signout` signs out.
  - Phone side: `web/src/lib/contacts/` (list, offer cards, sheets, the contact chat's `talk`) and `screens/Contacts.svelte`, `ContactChat.svelte`. Messages, the composer, reactions and replies work on `talking.now` (`web/src/lib/chat/talk.svelte.ts`), so both chats share them.
- Video calls (`server/realtime/room_call.go`; rules `server/domain/call`; relay `server/relay`):
  - `call{act}` from a phone: `ask` (from Lv 4, `level.Video`), `yes`, `no`, `cancel`, `end`, and `restart` with `gen`. Each phone gets `call{call}`: `state` (`ringing`, `live` or empty), `by` (who asked: that phone makes the WebRTC offer), `ms` live, `gen`, `past` (finished calls: `after`, `ms`) and `ice` (where to reach the relay, with a login for 6 hours).
  - `signal{gen, signal}` carries the offer, the answer and network candidates, passed to the other phone unread: only for the live call's current `gen`, at most 16 KB each and 400 per `gen`.
  - `gen` counts connections. A reloaded phone, or the asker when the connection fails, sends `restart`; both phones build a new one.
  - A deploy carries the call over (`SavedRoom.Call`).
  - Relay: off unless `TURN_PUBLIC_IP` is set (`server/.env.example`). Logins are short-lived and signed with a key made from `APP_KEY`; it relays only to public addresses, never into the server's own network. Each deploy copy runs its own on UDP `1<port>` (18001, 18002, set in `deploy/strangerlevel@.service`), and `TURN_RELAY_PORTS` (49160–49400) carries the video. Open those in the firewall, and point `TURN_HOST` (if a name) at the VPS without Cloudflare's proxy.
  - Without the relay (as on a laptop), phones only connect directly, which works on one network.
  - Phone side: `web/src/lib/call/` (`call.svelte.ts` state, `peer.ts` WebRTC, `media.svelte.ts` camera and mic, the screen, cards and sheets).
- `SERVER_MAX_CONNECTIONS` must stay well above the online count (default 8192 is too low); `LimitNOFILE` is raised in the systemd unit.

### Deploys without downtime (`deploy/`)

1. Caddy (own service) proxies to the live copy on port 8001 or 8002 (`deploy/Caddyfile`).
2. `deploy/deploy.sh` uploads a release, starts it on the other port (`strangerlevel@<port>.service`), waits for `/up`.
3. Caddy is pointed at the new port and reloaded; `stream_close_delay` keeps old sockets open meanwhile.
4. The old copy gets SIGTERM. Laravel's shutdown runs the `realtime-handoff` tick: the hub stops every room, saves it to `saved_rooms`, then sends every phone `reconnect` and closes with 1012 (`server/realtime/handoff.go`).
5. Phones reconnect through Caddy to the new copy, which takes the room back from SQLite when the first of its two people reconnects, with the same room ID, turns, keys and messages. Built 2026-12-13.
   - A saved room is encrypted with the app key (both copies share it), device IDs are hashed, and the row is deleted when it's picked up or once its 5-minute hold runs out.
   - Voice audio isn't carried over: those voice notes show "can't be played anymore".
   - For 10 seconds (`restoreGrace`) nobody is told their partner is away, so a deploy doesn't flash "away".
   - Tests: `TestAChatOutlivesADeploy` (two real copies, `npm run spike`) and `e2e/deploy.spec.ts` (browser, including a reload).

Not yet run against a real VPS.

### Spike results (2026-12-13, `npm run spike`)

1. **Device cookie in the raw WebSocket handler: works.** Read through `r.CookieValue` before `WrapHandler`; a tampered cookie gets 401.
2. **Shutdown: works, and fast.** On SIGTERM, Laravel's `RunOnShutdown` tick ran while the sockets were still open: both test phones got `reconnect` and close code 1012 within 1 ms, and the process exited 2 ms after SIGTERM (not after the 20 s timeout), because hijacked connections aren't counted as in-flight requests.

Known detail: `index.html` is a static file, so it doesn't run the web middleware. The app fetches `/online` first (which sets the device cookie), then opens the socket.

### Server rules

- The server decides XP, level, unlocks and game results. A Lv 1 room rejects voice notes; a Lv 3 room accepts game moves. The client only displays.
- Identity is a random device ID in an encrypted, HttpOnly cookie (`handlers/device`). No names, emails or phone numbers, ever: Google sign-in keeps only a hashed account ID.
- Rate limits per device ID and per IP; the IP is used in memory only.
- Stranger chat content never touches the disk, except the pre-encryption messages attached to a report, a stranger chat whose two people saved each other (it goes into their history), and a room saved for a few seconds during a deploy (encrypted with the app key, deleted when picked up or after the hold). Voice notes stay in memory. Contacts' chats are the exception: kept readable in `contact_messages`, voice notes included, until the contact is deleted.

### Folder layout

```
AGENTS.md, CLAUDE.md        this file; CLAUDE.md just imports it
package.json                npm workspaces (web) + scripts: dev, build, check, e2e, spike
playwright.config.ts        Playwright browser E2E config (390×844 mobile viewport, 1 worker)
e2e/                        Playwright browser E2E tests against the real binary + temp SQLite DB
scripts/                    check-lines.sh (200-line rule), check-go.sh, e2e-server.sh
deploy/                     Caddyfile, strangerlevel@.service, deploy.sh
server/                     Laravel Go app (module "app"); server/AGENTS.md has its conventions
  main.go, bootstrap/, routes/, services/, commands/, jobs/
  domain/level/             level table, thresholds, milestones
  domain/chat/              turns, rate limit, message log, E2E and voice note validation
  domain/safety/            report reasons, ban rules
  domain/stats/             names of the daily counters, chat length buckets
  domain/mood/              moods and who meets whom
  domain/contact/           saving each other: the offer, contact names
  domain/game/              Lv 3 games: Doodle Duel, Word Chain, the Ngobrol cards, their word lists, the score
  domain/call/              the Lv 4 video call and Lv 3 game voice: asking, ringing, live, reconnecting, past calls
  domain/photo/             256×256 square crop/resize, EXIF-stripping JPEG re-encode, server-side Lv 1–3 blur
  models/                   safety.go (blocks, reports, bans), rooms.go (rooms saved at a deploy), stats.go (daily counts), contacts*.go and logins.go (contacts, their chats, Google sign-ins), photos.go (profile photos & blur variants), admin*.go (who is an admin, what the dashboard reads)
  realtime/                 hub, conn, protocol, matchmaker, room (+ room_chat, contact_live, photos)
  relay/                    the TURN relay for video calls (pion/turn)
  handlers/                 device/, socket/, online/, spa/, account/ (Google sign-in), voice/ (a contact's voice notes), photo/ (symmetric Lv 1–4 photo upload/serve), admin/ (the dashboard's API)
  database/migrations/
  tests/feature/            HTTP tests; tests/spike/ runs the real binary (-tags spike)
  public/                   build output of web/ (ignored by git)
web/                        Svelte app
  src/design/               tokens/, css.ts, index.ts, global.css
  src/lib/                  components/, chat/ (chat state, Web Crypto E2E, chat UI), safety/ (18+ check, report, block, ban sheets), reactions/ (picker, badge, every-emoji sheet), reply/ (swipe, quote, reply bar), mood/ (home mood row, fallback card), contacts/ (saving, the list, a contact's chat), photo/ (symmetric Lv 1–4 unblur store & sheet), games/ (game list, invite and result cards, the game screen, Wordle Duel, MiniChat, live voice), call/ (video call: WebRTC, camera, call screen, cards), ngobrol/ (Same Question, This or That, Two Truths, Rate It cards), analytics/ (the consent banner, Google Analytics and its events), admin/ (the owner's dashboard), voice/ (record, play, voice note UI), realtime/, i18n/ (id.json, en.json)
  src/screens/              one component per screen
  design.plugin.ts          turns the tokens into CSS variables at build time
  emoji.plugin.ts           builds the emoji list for the "+" sheet at build time
```


## 6. Development rules and conventions

- Read this file first. Update it in the same change whenever something is decided, with the status label. Move items from §7 into the right table once the owner decides.
- Never decide an OPEN item yourself. Ask, then record the answer here.
- Privacy first: anonymous by default; store the minimum; no real names; never put personal data in URLs or logs; stranger chat content never stored by the server (saved contacts' history is the one exception, §2).
- Ship small: MVP first (§2 core loop, Lv 1–2, rejoin, reports), then contacts, games and video.
- All UI strings live in `web/src/lib/i18n/id.json` and `en.json`; no hard-coded copy.
- Follow the design rules in §4 for every UI change.
- Git: one developer, so work **directly on `main`**: commit (and push) each piece once it works and `npm run check` passes. No feature branches. Never commit secrets (`.env` stays out of git).

### Every file is at most ~200 lines

Applies to backend and frontend source (`.go`, `.ts`, `.svelte`, `.css`, `.js`, `.sh`); `scripts/check-lines.sh` fails above 200. When a file grows, split it by responsibility, not by line count.

### Design system (web)

- Every design value lives **once** in `web/src/design/tokens/`: `color`, `spacing`, `layout`, `radius`, `size`, `font`, `text`, `weight`, `leading`, `tracking`, `duration`, `easing`, `glass`, `layer`.
- In CSS use the variables: `var(--spacing-xl)`, `var(--radius-pill)`, `var(--color-accent)`, `var(--glass-fill)`. Names are `--<group>-<key>` in kebab case (`onAccent` → `--color-on-accent`).
- In TypeScript use `v` from `$design`: `v.spacing.xl` is `'var(--spacing-xl)'`. Use `tokens` only when you need a raw number (SVG geometry).
- Never write a raw color, size, duration or z-index in a component. Missing value? Add a token first.
- Write `-webkit-backdrop-filter` **before** `backdrop-filter`. The other way round, the build's minifier keeps only the prefixed one and Chrome shows no blur at all (that hid every glass blur in builds until 2026-12-13).
- Svelte transitions: use `web/src/lib/motion.ts`. A transition on a component's root plays when the `{#if}` around it toggles, not when its screen appears; give each sheet its own `{#if}` branch so it can animate.
- Spacing scale: `2xs` 4, `xs` 8, `s` 12, `m` 16, `l` 24, `xl` 32, `2xl` 48, `3xl` 64. Layout: `gutter` 22, `block` 24, `section` 32.
- `design.plugin.ts` generates the CSS variables at build time; editing a token reloads the dev server.

### Code conventions

- Go follows Laravel Go's conventions (`server/AGENTS.md`) plus the clean-architecture rule in §5.
- Go: `gofmt`, `go vet`, `go test -race ./...` must pass. Shared in-memory state lives in one goroutine (rooms, matchmaker) or behind a mutex; never both.
- Level names, unlocks and XP rules live only in `server/domain/level/`.
- Validate every incoming WebSocket message on the server.
- Database changes only through migrations.
- Svelte: TypeScript, runes, one component per file (`PascalCase.svelte`), screens in `src/screens/`, shared UI in `src/lib/components/`.
- Keep dependencies few; say why a new one is needed in the commit message.
- Realtime features get a Go test with two WebSocket clients.
- **Browser E2E tests (`e2e/*.spec.ts`):** new user-facing flows that need a real browser (two-phone UI, Web Crypto/wire checks, storage/cookies, theme/locale, sheets) get a Playwright test and `npm run e2e` must pass before pushing. Keep pure rules, edge cases, and clock-heavy logic (turn gaps, bans, hold expiry) in Go tests. Reuse `e2e/helpers.ts` (`openPhone`, `matchPair`), always close every `Phone` context in `try / finally` (tests share one matchmaker queue), query by accessible role/text (not CSS classes), and keep each spec ≤ 200 lines.
- Commit messages: short imperative subject ("Add rejoin window to room").

### Commands (from the repo root)

| Command | Does |
|---|---|
| `npm install` | Install web dependencies (npm workspaces) |
| `npm run dev:server` | Go server on :8000 with live reload (needs `server/.env`, copy `.env.example` and run `go run . key:generate`) |
| `npm run dev:web` | Vite on :5173, proxying `/ws` and `/online` to the server. Tabs share one device cookie (cookies ignore ports), so test a chat with a second, scripted client |
| `npm run build` | Build the web app into `server/public/`, then the Go binary |
| `npm run check` | 200-line rule, Svelte type check, gofmt, domain import rule, vet, tests with `-race` |
| `npm run e2e` | Build the app and run the Playwright browser E2E suite against a temporary SQLite DB (`npm run e2e:run` skips the rebuild). `E2E_SLOW=1` adds the video call test, which climbs to Lv 4 (over 5 minutes) |
| `npm run spike` | Run the real binary: device cookie, shutdown hand-off, a chat surviving a deploy |
| `./app stats` | On the server: the daily counts (chats, average length, skips, rejoins, levels, voice notes) |
| `./app admin:link` | A one-time link (10 minutes) that makes the browser opening it an admin of `/admin`; `./app admin:clear` removes every admin |
| `DEPLOY_HOST=user@vps sh deploy/deploy.sh` | Zero-downtime deploy (not yet tried on the real VPS) |

## 7. Open decisions (owner must decide)

1. **Frontend**: keep the Svelte single-page app, or go back to Svelte through Inertia?
2. **Brand**: final name casing ("strangerlevel" vs "StrangerLevel") and domain (goes on a Cloudflare account the owner controls). Logo decided (Option D · Geometric SL Monogram, 2026-12-16).

## 8. Next up (updated 2026-12-15)

Where things stand: Lv 1–4 plus past-Lv-4 XP, symmetric Lv 1–4 photo unblur, live presence/games/video calls in contacts, 9 games (including 40k-word Word Chain with intro, Wordle Duel + minimizable floating chat, live voice during Adu games), admin dashboard, analytics consent + GA4, safety and stats are all built and pushed. Nothing runs on the real VPS yet. In order:

### A. Launch (needs the owner first)

1. **Domain** (owner): buy it, put it on a Cloudflare account the owner controls (§7 item 5).
2. **First VPS deploy**: SSH access to Sumopod, Caddy as its own service, `server/.env` (APP_KEY, APP_URL, Google OAuth if wanted), firewall open for 80/443, the relay's UDP 18001–18002 and 49160–49400, `TURN_PUBLIC_IP`/`TURN_HOST` set. Then `DEPLOY_HOST=user@vps sh deploy/deploy.sh` and check a deploy keeps a chat alive.
3. **Bot check** (decided, §2 item 9, not built): Cloudflare Turnstile, invisible, once a day for a new device, before matching. Needs the domain for its keys.
4. **Privacy policy** (built 2026-12-16 at `/privacy`, linked from Home's fine print; `e2e/privacy.spec.ts`).
5. **Real-phone pass**: iPhone Safari (voice note format, swipe-to-reply against the back gesture), and a video call between two mobile networks through the relay.
6. **Analytics** (decided 2026-12-15, not built): turn on Cloudflare Web Analytics with the domain; set `GA_MEASUREMENT_ID` once the owner has a measurement ID (the banner and GA are built).

### B. Offered, not decided

- A testing-only setting for Google's public STUN server, so calls connect across Wi-Fi networks before the VPS. Off by default: it shows each phone's IP to Google.

### C. Local testing notes

- The local app runs behind a Cloudflare quick tunnel; its link changes each time the tunnel starts. Restart the app with SIGTERM: rooms are saved and picked up again.
- To raise a test room's level, use the admin dashboard's Chat page (`./app admin:link` first). Thresholds: 12, 40, 100.
- `./app admin:link` prints a localhost link; over the tunnel, keep the `/admin/claim/<code>` part and swap the host for the tunnel's.
- Starting quick tunnels often gets refused with status 429 for a while; ask again every few minutes. A new tunnel's name may not resolve on the laptop for a minute or two even when phones already reach it.

### D. Bug reports to look into

- Fixed 2026-12-15: jumping a room down and back up a level from `/admin` inserted a duplicate `level-{n}` key in `chat.items`, crashing Svelte's keyed list and leaving `ChatWire.#recv` permanently rejected so no further messages rendered. Deduplicated level cards and guarded `#recv` with `.catch(() => {})` (`web/src/lib/chat/chat.svelte.ts`, `wire.ts`, `e2e/admin.spec.ts`).
- Fixed 2026-12-15: bare `in:rise` and `in:pop` now check `typeof origin === 'string'` in `web/src/lib/motion.ts` so they never write `transform-origin: [object Object]`.
