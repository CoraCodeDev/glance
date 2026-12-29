# Contributing to Glance

Thanks for your interest in Glance. The full project rules for agents and
maintainers live in [`AGENTS.md`](AGENTS.md); this is the short version
for contributors.

## How changes land

- **One story, one branch.** Work on a branch named
  `feature/GLA-XX-short-slug` (Jira key in the branch name) created from
  the latest `main`. Never commit directly to `main`.
- **Stories first.** A change should map to a Jira story with a scoped
  plan and testable acceptance criteria. If those are missing, add them
  before writing code.
- **Pull requests only.** Open a PR against `main`; it needs review and
  green CI before merging. Do not force-push to `main`.
- **Commit style.** Conventional Commits with the Jira key, e.g.
  `feat(GLA-15): add chi router and health endpoint`. Keep each commit
  focused on one logical change.

## Build and test

Backend (Go):

```bash
cd backend
go build ./...
go test ./...
```

CI (`.github/workflows/ci.yml`) runs `golangci-lint`, `go build` and
`go test ./...` on every pull request — all must pass.

ESP32 firmware (MicroPython):

```bash
cp esp32/config.example.py esp32/config.py   # fill in locally, never commit
mpremote cp esp32/main.py :main.py
mpremote reset
```

Test firmware changes on real hardware where you can. For C3-Zero builds
follow `docs/esp32-c3-migration.md`.

## Rules of the road

- Never commit secrets: `.env` and `esp32/config.py` are gitignored and
  must stay that way. Use the `*.example` files as templates.
- Keep changes scoped to the story. Scope changes go back to planning,
  not into the same PR.
- Code in this repo is MIT-licensed (see `LICENSE`). The 3D enclosure is
  licensed separately — see [`hardware/README.md`](hardware/README.md).
- Security issues: follow [`SECURITY.md`](SECURITY.md) — please do not
  post exploit details or credentials in public issues.
