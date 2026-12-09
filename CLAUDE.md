# budgetter-be

Go API for Budgetter. Setup, commands, configuration and layout are in `README.md`.

## Contract

`proto/budget/v1/` is the source of truth for the API. Features fix it during the grilling session, before code starts. As a feature worker, implement the committed `.proto` as is. If it cannot work, stop and report the problem instead of editing it.

After any `.proto` change: `buf lint`, `buf generate`, and commit `gen/` with it.

## Library docs

Look up a library's API in Context7 (`.mcp.json`) before writing code against it. Pass the version from `go.mod`. Known IDs:

| Library | Context7 ID |
|---|---|
| pgx | `/jackc/pgx` |
| protobuf-go | `/protocolbuffers/protobuf-go` |
| Buf CLI | `/websites/buf_build` |

## Worktrees

`.env` is gitignored, so a new worktree has none. Copy it from `/Users/mathias/Development/budgetter/budgetter-be/.env`. Feature workers leave the Compose stack and ports 8080 and 5432 to the coordinator, which runs the end-to-end check. Tests use fakes such as `fakeDB` in `internal/server/server_test.go`.

## Before every push

This repo is public and workers push unattended.

1. `.env` stays untracked. Confirm `git status --porcelain` lists no `.env`, `*.local.env`, `*.dump` or `pgdata/`.
2. Scan the outgoing diff for secrets and personal data:
   ```sh
   git diff origin/main...HEAD | grep -nEi '(api_?token|password|secret|bearer [a-z0-9]{16,}|[a-f0-9]{64}|BEGIN [A-Z ]*PRIVATE KEY)'
   ```
   Every hit must be a placeholder (`change-me`), a variable name, or a test fixture value. Anything else blocks the push until it is removed from history.
3. `go test ./...` passes.

## Specs

Feature specs live in `docs/features/NN-name.md`. The spec's Acceptance section defines done.
