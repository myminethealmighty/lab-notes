# Setup Status — Laravel PHP / Go / Rust Lab

Local laptop lab notes. No hostnames, usernames, or absolute home paths.

**Step 1:** folders + toolchain  
**Step 2:** app scaffolds  
**Step 3:** MySQL alignment + Customer API  
**Step 4:** k6 scripts + Redis + smoke / load / stress  
**Fair pass:** nginx+php-fpm PHP, Go binary, Rust `--release`

## Apps

| App | Path | Framework | DB (local default name) |
|-----|------|-----------|-------------------------|
| PHP | `apps/php/laravel-php-api` | Laravel PHP | `lab_perf_php` via `DB_*` (+ optional `DB_SOCKET`) |
| Go | `apps/go/laravel-go-api` | `go.laravel.com` + `db/mysql` | `lab_perf_go` via `DATABASE_URL` (**TCP** — driver hardcodes `Net=tcp`) |
| Rust | `apps/rust/laravel-rust-api` | `laravel-rust` + `database-mysql` | `lab_perf_rust` via MySQL unix socket when configured |

Shared contract: `database/{README.md,schema.sql,SEED.md}`

Seed: **1,000** customers (`SEED_CUSTOMERS=1000`). Larger targets (10k / 100k) are optional; do not run 100k on a first pass.

## API contract (root paths, no `/api` prefix)

`GET/POST /customers`, `GET/PUT/DELETE /customers/{id}`, `GET /customers/search?q=`, `GET /benchmark/{cpu,json,cache}`, `GET /health`

Go note: empty `APIPrefix` may still default to `/api` in Laravel for Go; lab routes use bare root paths without CSRF where needed.

## Step 3 smoke (MySQL up)

| Check | PHP :8001 | Go :8002 | Rust :8003 |
|-------|-----------|----------|------------|
| migrate:fresh + seed 1000 | OK | OK | OK |
| `GET /health` | ok | ok | ok |
| `GET /customers?per_page=2` | total 1000 | total 1000 | total 1000 |
| CRUD + search + benchmark endpoints | OK | OK | OK |

## Step 4 — k6

Scripts under `benchmarks/k6/` (`smoke`, `load`, `stress`, `spike`, `endurance`).  
`BASE_URL` + `RUNTIME` env; defaults PHP `:8001`, Go `:8002`, Rust `:8003`.

### Earlier pass (unfair servers)

PHP `artisan serve`, Go release binary, Rust **debug** `cargo run`. Numbers kept for contrast only.

### Fair pass — production-ish local servers

| Runtime | How served |
|---------|------------|
| PHP | nginx + php-fpm (configs under `runtime/php/`), `APP_DEBUG=false`, Redis cache |
| Go | `go build` binary, `serve --host=127.0.0.1 --port=8002` |
| Rust | `cargo build --release` binary on `:8003` |

**Fair stress** (k6 summary JSON, zero errors):

| Runtime | RPS | p50 ms | p90 ms | p95 ms |
|---------|-----|--------|--------|--------|
| PHP | 1268.03 | 2.87 | 6.04 | 9.10 |
| Go | 1373.14 | 1.37 | 3.02 | 3.63 |
| Rust | 1407.80 | 0.89 | 1.75 | 2.10 |

Artifacts: `benchmarks/results/{php,go,rust}/` (`fair-*.json`).

### fix-php — MySQL connect errors under stress

**Cause:** many php-fpm workers opening short TCP connections to MySQL exhausted ephemeral ports (`Can't assign requested address`) → HTTP 500 on DB routes.

**Fix:** PHP `DB_SOCKET` to the local MySQL unix socket; raise MySQL `max_connections` for the lab session; rebuild config cache / restart fpm. After fix, PHP fair-stress error rate went from ~27% to **0%**.

### MySQL transport alignment

| Runtime | Transport | Notes |
|---------|-----------|-------|
| PHP | unix socket | via `DB_SOCKET` |
| Rust | unix socket | via connector options / `DATABASE_URL` socket query |
| Go | TCP | beta driver hardcodes TCP |

### Monitoring (Docker)

Compose: `monitoring/docker-compose.yml` — Grafana `:3000`, Prometheus `:9090`, cAdvisor `:8080`, node-exporter `:9100`. Host charts are not a substitute for k6 API RPS.

## Remaining caveats

1. Local laptop only — shared CPU/RAM/MySQL/Redis with desktop noise.
2. PHP is nginx+php-fpm here, not Octane/FrankenPHP.
3. Go MySQL stays TCP while PHP/Rust can use unix socket.
4. k6 summary-export has no p99 in the JSON used here.
5. cAdvisor on Docker Desktop may see the Linux VM, not bare metal — read host charts carefully.

## Useful commands

```bash
cd benchmarks/k6
LABEL=fair ./run-all.sh load
LABEL=fair ./run-all.sh stress

cd monitoring
docker compose up -d
```
