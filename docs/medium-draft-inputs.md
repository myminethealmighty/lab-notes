# Medium draft inputs — Laravel PHP / Go / Rust lab

Measured numbers + methodology only. Local laptop lab — not dedicated article hardware.  
Canonical status: `SETUP-STATUS.md`.

## Methodology (fair pass)

| Item | Setting |
|------|---------|
| Seed | 1,000 customers per DB (`lab_perf_{php,go,rust}`) |
| Cache | Redis, `CACHE_STORE=redis`, `APP_DEBUG=false` |
| PHP server | nginx + php-fpm (unix socket to FPM) |
| Go server | `go build` release binary, `serve :8002` |
| Rust server | `cargo build --release`, `serve :8003` |
| MySQL | PHP + Rust via unix socket; Go remains TCP (driver hardcodes `Net=tcp`) |
| k6 | same `load.js` / `stress.js`; `LABEL=fair` |
| Endpoints | `/health`, `/customers`, `/customers/search`, `/benchmark/json` |
| Metrics source | k6 `--summary-export` JSON (no p99 in export; p50 = `med`) |

Do **not** claim production ranking from a laptop. Call out remaining unfairness (desktop noise, Go TCP vs PHP/Rust socket, no Octane/FrankenPHP).

## Fair load (from JSON)

| Runtime | Artifact | RPS | err | p50 ms | p90 ms | p95 ms | avg | max |
|---------|----------|-----|-----|--------|--------|--------|-----|-----|
| PHP | `fair-load-20261204-220053` | 197.93 | 0% | 5.42 | 8.69 | 9.74 | 5.39 | 37.38 |
| Go | `fair-load-20261204-214215` | 209.88 | 0% | 1.82 | 4.16 | 4.87 | 2.23 | 45.00 |
| Rust | `fair-load-20261204-214416` | 212.31 | 0% | 1.37 | 3.03 | 3.73 | 1.64 | 30.13 |

## Fair stress (from JSON)

| Runtime | Artifact | RPS | err | p50 ms | p90 ms | p95 ms | avg | max |
|---------|----------|-----|-----|--------|--------|--------|-----|-----|
| PHP | `fair-stress-20261204-220254` | 1268.03 | 0% | 2.87 | 6.04 | 9.10 | 3.87 | 197.35 |
| Go | `fair-stress-20261204-214803` | 1373.14 | 0% | 1.37 | 3.02 | 3.63 | 1.66 | 293.31 |
| Rust | `fair-stress-20261204-214944` | 1407.80 | 0% | 0.89 | 1.75 | 2.10 | 0.99 | 12.40 |

Artifacts: `benchmarks/results/{php,go,rust}/`

## Story beats

1. Same Customer API contract across PHP / Go / Rust Laravel stacks.  
2. Unfair first pass (artisan + Rust debug) inflated PHP stress latency and hurt Rust p95.  
3. Fair servers + PHP MySQL unix socket fixed stress 500s (`Can't assign requested address`).  
4. Rust release binary was the biggest latency win among the three.  
5. Monitoring Compose is for host/container charts — not a substitute for k6 JSON.
