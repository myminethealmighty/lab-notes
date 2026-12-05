# Laravel PHP / Go / Rust Lab

A small local experiment: the same Customer API on Laravel PHP, Laravel for Go, and Laravel for Rust, with shared MySQL schemas, Redis cache, k6 load scripts, and optional Prometheus/Grafana host monitoring.

Suggested public repo name: `laravel-php-go-rust-lab`.

## What this is

- **Not** a production ranking or language winner announcement.
- A fair-ish laptop lab so a PHP/Laravel developer can feel process-model and runtime differences (php-fpm vs long-lived binaries, GC vs ownership, release builds, MySQL sockets vs TCP).
- Concept notes for an article live under `docs/medium-article-draft.md`. Measured appendix numbers are preliminary.

## Layout

```
apps/php/laravel-php-api/     Laravel PHP
apps/go/laravel-go-api/       Laravel for Go (MySQL TCP in current beta driver)
apps/rust/laravel-rust-api/   Laravel for Rust (MySQL; unix socket supported)
database/                     Shared schema + seed notes
benchmarks/k6/                Smoke / load / stress / spike / endurance
monitoring/                   Prometheus, Grafana, cAdvisor, node-exporter
runtime/php/                  Optional nginx + php-fpm configs for local fair runs
docs/                         Article draft + media screenshots
```

## Prerequisites

- PHP 8.4+, Composer, nginx + php-fpm (for fair PHP runs)
- Go toolchain (for Laravel Go)
- Rust + Cargo (for Laravel Rust; always use `--release` for comparisons)
- MySQL, Redis
- k6
- Docker (optional, for monitoring stack)

Copy each app’s `.env.example` to `.env` and set local credentials. Never commit `.env`.

## Quick start

```bash
# Databases (names are local lab defaults — change freely)
mysql -uroot -e "CREATE DATABASE IF NOT EXISTS lab_perf_php; CREATE DATABASE IF NOT EXISTS lab_perf_go; CREATE DATABASE IF NOT EXISTS lab_perf_rust;"

cd apps/php/laravel-php-api && cp -n .env.example .env && php artisan key:generate
# edit .env DB_* then:
php artisan migrate:fresh --seed

cd ../go/laravel-go-api && cp -n .env.example .env
# edit DATABASE_URL then:
go run . migrate:fresh -n && SEED_CUSTOMERS=1000 go run . db:seed -n

cd ../rust/laravel-rust-api && cp -n .env.example .env
# edit DATABASE_URL / DB_* then:
cargo run -- migrate:fresh -n && SEED_CUSTOMERS=1000 cargo run -- db:seed -n
```

Shared HTTP paths (root, no `/api` prefix): `/health`, `/customers`, `/customers/search`, `/benchmark/cpu|json|cache`.

Default local ports in scripts: PHP `:8001`, Go `:8002`, Rust `:8003`.

## k6

```bash
cd benchmarks/k6
./run-all.sh smoke
LABEL=fair ./run.sh stress php
```

Results land under `benchmarks/results/{php,go,rust}/` (gitignored by default).

## Monitoring (optional)

```bash
cd monitoring
docker compose up -d
```

Grafana `:3000`, Prometheus `:9090`, cAdvisor `:8080`, node-exporter `:9100`. Host charts do not replace k6 for API RPS.

## Fair comparison notes

- Prefer nginx + php-fpm for PHP (not `artisan serve`).
- Prefer `cargo build --release` for Rust.
- Prefer a `go build` binary for Go.
- PHP and Rust can use a MySQL unix socket; the Go MySQL driver in the beta used here hardcodes TCP — document that caveat when you compare.
- Turn `APP_DEBUG` off; use Redis for cache when measuring.

## Community / License

- **License:** [MIT](LICENSE) — Copyright (c) 2026 Min Khant Thar
- **Code of Conduct:** [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) (Contributor Covenant v2.1)
- **Security:** [SECURITY.md](SECURITY.md) — report vulns via GitHub Security Advisories (not public issues)
- **Contributing:** [CONTRIBUTING.md](CONTRIBUTING.md) — fork, branch, PR, and local setup pointers

This lab is intended for open-source sharing under the name `laravel-php-go-rust-lab` when a public remote is ready.
# lab-notes
