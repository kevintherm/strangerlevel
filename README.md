# strangerlevel

Level up with strangers. An anonymous chat that pairs you with a random person, and the longer you both talk, the more opens up: voice notes, games, video calls.

- `server/` — Go backend on [Laravel Go](https://github.com/laravel/go-framework), with realtime built in
- `web/` — Svelte app and design system
- `deploy/` — Caddy, systemd and the zero-downtime deploy script

## Run it locally

```sh
npm install
cp server/.env.example server/.env
(cd server && go run . key:generate)
npm run dev:server   # :8000
npm run dev:web      # :5173
```

`npm run check` runs every check. Everything about the project, decisions included, is in [AGENTS.md](AGENTS.md).
