# k6 benchmarks

Same scripts against each Laravel runtime. Results go under `../results/{php,go,rust}/`.

## Defaults

| Runtime | `BASE_URL` |
|---------|------------|
| PHP | `http://127.0.0.1:8001` |
| Go | `http://127.0.0.1:8002` |
| Rust | `http://127.0.0.1:8003` |

Scripts: `smoke.js`, `load.js`, `stress.js`, stubs `spike.js` / `endurance.js`.

Endpoints hit every iteration: `/health`, `/customers`, `/customers/search`, `/benchmark/json`.  
`/benchmark/cpu` only when `INCLUDE_CPU=1` (and at low probability).

## Start apps

```bash
cd apps/php/laravel-php-api && php artisan serve --host=127.0.0.1 --port=8001
cd apps/go/laravel-go-api && go run . serve --host=127.0.0.1 --port=8002
cd apps/rust/laravel-rust-api && cargo run -- serve --host=127.0.0.1 --port=8003
```

## Run one runtime

```bash
cd benchmarks/k6
./run.sh smoke php
./run.sh load go
./run.sh stress rust
```

## Run all runtimes for a scenario

```bash
./run-all.sh smoke
```

JSON summaries land in `../results/<runtime>/<scenario>-<timestamp>.json`.
Do not invent numbers — only trust files k6 writes.
