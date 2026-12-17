# Repository Guidelines

## Structure

Spese serves a mobile-first React dashboard from one Go binary. Firefly III owns the financial data. The entry point is `cmd/spese/main.go`. Use `internal/firefly` for read-only HTTP access, `internal/finance` for calculations, `internal/dashboard` for Shored snapshots and the versioned API, and `internal/spa` for embedded assets. UI code lives in `frontend/src/dashboard`. Older decisions in `docs/adr` describe previous versions.

## Development

- Use `nix develop` or `make dev` for the development shell.
- Run `make run-demo` with synthetic data or `make run` with Firefly settings.
- Install pinned frontend dependencies with `make frontend-install`. Use Node 24.
- Run `make build` to update tracked `web/dist` assets and build the binary. Use `make linux` for Docker and `make nix-build` for Nix.
- Run `make test` before a PR for Go race tests, TypeScript checks and Vitest. Run `make lint` for vet and frontend linting.
- Run `make test-e2e` with Chromium and WebKit for UI or API changes. Use `scripts/smoke.sh` against a running instance.

## Code and tests

Use `gofmt -s` and strict TypeScript. Keep packages small and domain-oriented. Preserve stable Firefly IDs and signed integer cents. Add comments for non-obvious intent, invariants and external constraints. Keep the four read endpoints and `internal/dashboard/openapi.yaml` in sync.

Place tests beside their implementation. Prefer table-driven Go tests for parsing and validation. Use Vitest with Testing Library for the SPA. Start with a failing test when practical. Keep mobile targets accessible and verify the four views at narrow widths.

## Changes and reviews

History uses Conventional Commits such as `fix(finance): close projections on the final calendar day`. Keep changes atomic and scoped by intent. PRs should explain the behavior, include verification commands and relevant issues or ADRs, and use synthetic screenshots for visible changes.

## Private data

Keep credentials, personal transactions, local databases, private module sources, and real screenshots out of version control. Load the Firefly token from `FIREFLY_TOKEN_FILE` only on the server. Use `GOPRIVATE=github.com/prodzombie/shored` when calling Go directly.
