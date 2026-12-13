# server/ — Laravel Go app

Read the root [AGENTS.md](../AGENTS.md) first: product decisions, architecture, the 200-line rule and open questions live there. This file covers working inside the Go app.

**Laravel Go is not PHP Laravel.** Never guess its APIs from PHP Laravel or other Go frameworks. Use the `writing-laravel-go-apps` skill in `.agents/skills/` to find the docs for the installed `go.laravel.com` version.

## Layout (clean architecture inside Laravel Go's conventions)

- `domain/` — the rules (levels, XP, matching, rooms). Pure Go: no `go.laravel.com`, no other `app/` packages. `scripts/check-go.sh` enforces it.
- `realtime/` — WebSocket transport: hub, connections, room goroutines. Uses `domain/`; no Laravel imports.
- `handlers/` — HTTP edge, one package per feature (`device`, `socket`, `online`, `spa`). Middleware lives with its feature (`device.Ensure`).
- `services/` — composition root: `services.New` builds the hub once; reach it with `services.From(ctx)`.
- `bootstrap/app.go` — routes, middleware, ticks (the `realtime-handoff` shutdown tick), SQLite driver.
- `routes/web.go` — every route; all of them run the `web` group (encrypted cookies).
- `models/`, `database/migrations/` — persistence. `models.Safety` (blocks, reports, bans) implements `realtime.Safety`; it holds the app's context from `app.Context`, since the hub runs outside requests.
- `tests/feature/` — HTTP tests with `tests.New(t)`. `tests/spike/` runs the real binary (`-tags spike`).
- `public/` — the built web app (from `../web`), served as static files; ignored by git.

## Commands

- Tests: `go test -race ./...`; spike: `go test -tags spike -v -count=1 ./tests/spike`
- App commands: `go run . <command>` (e.g. `go run . route:list`, `go run . migrate`, `go run . key:generate`)
- Vet and format: `go vet ./...`, `gofmt -w .`
- Local setup: `cp .env.example .env && go run . key:generate`

## Conventions

- Check sibling files before adding code and match their patterns. Organize by domain; don't create folders speculatively.
- Lean, resource-oriented handlers (`Index`, `Show`, `Store`, …). An operation that doesn't fit gets its own small handler package.
- Expressive, direct Go: clear domain names, short functions, shallow structure. No speculative repositories or wrapper interfaces; an interface only where `domain/` needs something from outside.
- Comments only for a non-obvious *why*.
- Tests focus on app behavior: HTTP feature tests with subsystem fakes, realtime tests with two WebSocket clients. Don't test the framework.
- Raw WebSocket handlers: read the device with `device.ID(r)` before `web.WrapHandler`; the hijacked connection isn't tracked by Laravel's shutdown, so the hub handles its own hand-off.
- Routes that hijack the connection (WebSockets) need `.Timeout(0)`. Otherwise the route's timeout wrapper registers an `OnFinish` cleanup, and Laravel flushes the already-hijacked response after the handler returns: `http: panic serving ... nil pointer dereference` on every socket close (go.laravel.com v0.3.0, `web/request.go:99`).

## Skills

Load the relevant skill under `.agents/skills/`: `writing-laravel-go-apps`, `database-and-models`, `validation-and-input`, `auth-and-authorization`, `queues-and-workflows`, `testing-laravel-go-apps`, `upgrading-laravel-go`.
