# Contributing

Thanks for helping improve this lab. Keep changes focused, scrubbed of personal paths/secrets, and easy to reproduce on another machine.

## Before you start

1. Read the root [README.md](README.md) for layout, prerequisites, and fair-comparison notes.
2. Follow the [Code of Conduct](CODE_OF_CONDUCT.md).
3. For security issues, use [SECURITY.md](SECURITY.md) — do not file public issues for vulns or secrets.

## Fork, branch, pull request

1. Fork the repository (once it is public on GitHub).
2. Clone your fork and create a topic branch from the default branch:

   ```bash
   git checkout -b feat/short-description
   ```

3. Make a small, reviewable change. Prefer one concern per PR.
4. Push the branch to your fork and open a pull request against the upstream default branch.
5. In the PR description, say what changed, how you tested it, and which runtime(s) you touched (`php`, `go`, `rust`, `k6`, `monitoring`, or docs).

### Commit tips

- Use clear, imperative subjects (`Add k6 fair-load label`, not `fixed stuff`).
- Do not commit `.env`, credentials, home directory paths, or large binary dumps under `benchmarks/results/`.

## Local setup

Point to the README for install and migrate/seed steps:

- Prerequisites and Quick start → [README.md](README.md)
- Optional monitoring → `monitoring/` (see README)
- Shared schema notes → `database/`
- k6 scripts → `benchmarks/k6/`

Copy each app’s `.env.example` to `.env` locally. Never commit `.env`.

## Code style basics (three apps)

Keep the Customer API contract aligned across runtimes when you change routes or payloads: `/health`, `/customers`, `/customers/search`, `/benchmark/cpu|json|cache`.

### PHP (`apps/php/laravel-php-api`)

- Follow normal Laravel / PSR style; prefer existing project patterns.
- Prefer `nginx` + `php-fpm` for fair runs (not `artisan serve` alone).
- Keep `APP_DEBUG` off for measurement-oriented changes.

### Go (`apps/go/laravel-go-api`)

- Use `gofmt` (and `go vet` when practical) before opening a PR.
- Document MySQL **TCP** caveats if you change the DB connection path.
- Prefer a release `go build` binary for comparison claims.

### Rust (`apps/rust/laravel-rust-api`)

- Prefer `cargo fmt` and `cargo clippy` when practical.
- Always note `--release` for fair latency/throughput comparisons; do not treat debug builds as equal.
- Keep ownership/async changes readable; avoid drive-by refactors.

### Benchmarks and monitoring

- k6 scripts should stay label-friendly and free of machine-specific absolute paths.
- Compose monitoring files should keep lab labels generic (for example `lab=laravel-php-go-rust-lab`).

## Docs and media

- Article draft and screenshots live under `docs/`. Scrub personal or brand-sensitive UI chrome from new screenshots when possible.
- Update [SETUP-STATUS.md](SETUP-STATUS.md) only when the lab’s runnable status actually changes.

## Questions

Use GitHub Discussions or Issues for non-security questions once the public repo exists. For vulnerabilities, see [SECURITY.md](SECURITY.md).
