# Laravel Beyond One Runtime

**Subtitle:** What changes when the same Customer API runs on three Laravel runtimes — and what a local laptop lab shows

This article is a short research note for **Laravel** developers. Classic **Laravel** still runs on **PHP**. New betas also target **Go** and **Rust**. The shared idea is familiar: routes, models, env, and **Redis**. The runtimes are not the same.

The goal is not to pick a winner from a screenshot. The goal is to name the real trade-offs: memory, safety, concurrency, and deploy shape. A small local lab with one Customer API sits near the end. Those numbers are preliminary. They are not a production ranking.

---

## Three bets in plain terms

**PHP** optimizes for shipping web apps and team speed.  
**Go** optimizes for simple concurrency and long-lived network services.  
**Rust** optimizes for control and memory safety without a tracing garbage collector (**GC**).

**Laravel** for **Go** and **Laravel** for **Rust** ask a practical question: can one app vocabulary sit on three different runtimes? The betas are young. The runtime differences are old and real.

---

## Memory and garbage collection

| Topic | **PHP** | **Go** | **Rust** |
|-------|---------|--------|----------|
| Main model | Request work, then tear down | Long-lived process + concurrent **GC** | Ownership, moves, **RAII** (no tracing **GC**) |
| Safety focus | Runtime checks | Runtime + **GC** | Compile-time borrow checker |
| Typical server shape | **php-fpm** worker pool | One process, many goroutines | One process, threads / async |

**PHP** often frees memory as a request ends. That fits **php-fpm**.

**Go** keeps a concurrent **GC** in a long-lived process.

**Rust** does not ship a tracing **GC** for normal app memory. Ownership catches many use-after-free bugs at compile time.

### Tiny contrast: who owns the buffer?

**PHP**

```php
function buffer(): string
{
    $buf = str_repeat('x', 1024);
    return $buf;
}
```

**Go**

```go
func buffer() []byte {
	buf := make([]byte, 1024)
	return buf
}
```

**Rust**

```rust
fn buffer() -> Vec<u8> {
    let buf = vec![b'x'; 1024];
    buf
}
```

---

## Concurrency

| Topic | **PHP** (common deploy) | **Go** | **Rust** |
|-------|-------------------------|--------|----------|
| Overlap model | Many workers; one request per worker | Goroutines + scheduler | Threads and/or async (**Tokio** and friends) |
| Scale lever | `pm.max_children` and pool size | Tasks inside one process | Tasks inside one process + type rules |
| Learning cost | Familiar for **Laravel** teams | Moderate | Higher (ownership + async) |

**PHP** in production is still mostly **php-fpm**. Overlap comes from more workers, not thousands of tasks in one process.

**Go** made goroutines the product:

```go
func overlap() int {
	ch := make(chan int, 1)
	go func() {
		ch <- 1
	}()
	return <-ch
}
```

**Rust** can look similar with async, but the type system tracks shared mutation:

```rust
async fn overlap() -> i32 {
    let handle = tokio::spawn(async { 1 });
    handle.await.unwrap()
}
```

---

## Same Customer API shape

The lab keeps one route list across runtimes. Here is the same `/health` idea in each stack.

**PHP**

```php
public function __invoke(): JsonResponse
{
    $database = 'ok';
    try {
        DB::select('select 1');
    } catch (Throwable $e) {
        $database = 'error: '.$e->getMessage();
    }

    return response()->json([
        'status' => $database === 'ok' ? 'ok' : 'degraded',
        'runtime' => 'php',
        'database' => $database,
    ]);
}
```

**Go**

```go
func Show(r *web.Request) *web.Response {
	database := "ok"
	if _, err := db.Select[int](r, "select 1"); err != nil {
		database = "error: " + err.Error()
	}

	status := "ok"
	if database != "ok" {
		status = "degraded"
	}

	return web.JSON(map[string]string{
		"status":   status,
		"runtime":  "go",
		"database": database,
	})
}
```

**Rust**

```rust
pub async fn show() -> Json<serde_json::Value> {
    let database = match db::query!("SELECT 1").scalar::<i64>().await {
        Ok(_) => "ok".to_string(),
        Err(err) => format!("error: {err}"),
    };

    let status = if database == "ok" { "ok" } else { "degraded" };

    Json(json!({
        "status": status,
        "runtime": "rust",
        "database": database,
    }))
}
```

Routes stay aligned too: `/health`, `/customers`, `/customers/search`, `/benchmark/cpu|json|cache`.

---

## Process model and ops surprises

An **FPM** pool of *N* workers is roughly *N* copies of warm framework state. A **Go** or **Rust** server is usually one long-lived process with a connection pool.

In the local lab, many **FPM** workers opened many short **TCP** connections to **MySQL**. Ephemeral ports ran out. **Go** and **Rust** on the same machine, pooling inside one process, did not hit that failure. The **PHP** fix was a **MySQL** unix socket.

Most **Laravel** APIs are **I/O**-bound. The query plan often beats the language debate. **CPU**-bound work is where **Rust** and **Go** often earn a sidecar role.

---

## Deploy shape

| Topic | **PHP** | **Go** | **Rust** |
|-------|---------|--------|----------|
| What you ship | Source + **Composer** vendor + **FPM** + web server | Native binary (`go build`) | Native binary (`cargo build --release`) |
| App process | **php-fpm** + **nginx** / Apache (common) | One `serve` process | One `serve` process |
| Caveat | More moving parts at the app tier | Still need **DB**, **Redis**, config | Debug builds are not fair; use `--release` |

---

## Throughput vs latency

**Throughput** is requests per second (**RPS**).  
**Latency** is how long one request takes.  
You can raise **RPS** while **p95** gets worse. For API work, **MySQL** and **Redis** often dominate both.

---

## Local lab: same Customer API

The lab runs the same Customer API on **Laravel** **PHP**, **Laravel** **Go**, and **Laravel** **Rust**.

Shared routes. **Redis** on. Debug off. Small seeded dataset. Load tool: **k6**.

**PHP** used **nginx** + **php-fpm** (not `artisan serve`). **Go** and **Rust** used release binaries. **PHP** and **Rust** used a **MySQL** unix socket. **Go** stayed on **TCP**. No **Octane**. Local laptop only.

### Lab health check

[[IMG:apps-health.png]]
<!-- Medium caption: -->
Health checks on :8001 **PHP**, :8002 **Go**, :8003 **Rust**.

### Fair load (lighter traffic)

One row — not stacked walls of text (**PHP** | **Go** | **Rust**):

**PHP** — **197.93** RPS · err 0% · p50 5.42 ms · p90 8.69 ms · p95 9.74 ms  
**Go** — **209.88** RPS · err 0% · p50 1.82 ms · p90 4.16 ms · p95 4.87 ms  
**Rust** — **212.31** RPS · err 0% · p50 1.37 ms · p90 3.03 ms · p95 3.73 ms

[[IMG:fair-load-row.png]]
<!-- Medium caption: -->
Fair-load **RPS** side by side (**PHP** / **Go** / **Rust**).

Sample **k6** exports (public repo):

- [fair-load/php.json](https://github.com/myminethealmighty/lab-notes/blob/main/benchmarks/samples/fair-load/php.json)
- [fair-load/go.json](https://github.com/myminethealmighty/lab-notes/blob/main/benchmarks/samples/fair-load/go.json)
- [fair-load/rust.json](https://github.com/myminethealmighty/lab-notes/blob/main/benchmarks/samples/fair-load/rust.json)

Scripts: [benchmarks/k6](https://github.com/myminethealmighty/lab-notes/tree/main/benchmarks/k6). Sample index: [benchmarks/samples](https://github.com/myminethealmighty/lab-notes/tree/main/benchmarks/samples).

### Fair stress (heavier traffic)

Same sources, heavier traffic (**PHP** | **Go** | **Rust**):

**PHP** — **1268.03** RPS · err 0% · p50 2.87 ms · p90 6.04 ms · p95 9.10 ms  
**Go** — **1373.14** RPS · err 0% · p50 1.37 ms · p90 3.02 ms · p95 3.63 ms  
**Rust** — **1407.80** RPS · err 0% · p50 0.89 ms · p90 1.75 ms · p95 2.10 ms

[[IMG:fair-stress-table.png]]
<!-- Medium caption: -->
Fair-stress summary from **k6** (0% errors).

Sample **k6** exports (public repo):

- [fair-stress/php.json](https://github.com/myminethealmighty/lab-notes/blob/main/benchmarks/samples/fair-stress/php.json)
- [fair-stress/go.json](https://github.com/myminethealmighty/lab-notes/blob/main/benchmarks/samples/fair-stress/go.json)
- [fair-stress/rust.json](https://github.com/myminethealmighty/lab-notes/blob/main/benchmarks/samples/fair-stress/rust.json)

Two ops notes matter more than the ranking:

1. A **Rust** debug build is not fair next to a release binary. Stress **p95** moved from 13.55 ms (debug) to 2.10 ms (`--release`).
2. A mid-pass **PHP** run with about 27% errors was **MySQL** **TCP** ephemeral-port exhaustion, not a broken search query.

### Host monitoring

Host charts used **Prometheus**, **Grafana**, **cAdvisor**, and **node exporter**. They watch the machine. They do not replace **k6** for API **RPS**.

Important: a red **DOWN** on `:8001` / `:8002` / `:8003` in **Prometheus** is about the `/metrics` scrape path, not about the Customer API being offline for normal **HTTP**. The lab apps answer `/health` and the load routes. They do not expose a **Prometheus** exporter yet, so those scrapes return **404** and show **DOWN**. Infra jobs (**node**, **cadvisor**, **prometheus**) stay **UP**. That split is expected.

[[IMG:monitoring-explained.png]]
<!-- Medium caption: -->
Infra scrapes **UP**; app `/metrics` **404** is missing exporters, not offline apps.

---

## When to stay, when to switch

Stay on **Laravel** **PHP** when the product is a **Laravel** product: admin UI, domain workflows, the package ecosystem, and a team that already ships **PHP** well. About **1268** **RPS** at **0%** errors behind **nginx** and **php-fpm** on a laptop is not a crisis. Benchmarking `artisan serve` is.

Reach for **Laravel** **Go** when you want **Laravel**-shaped handlers, goroutine concurrency, and a single binary — and you accept a younger stack (and, today, **TCP** **MySQL** in that driver).

Reach for **Laravel** **Rust** when tail latency and **CPU**-bound request work matter, and the team can learn ownership and async. Always measure `--release` builds.

The hybrid path is still common: keep **PHP** for the monolith surface; move a hot read or compute path to **Go** or **Rust** behind the same **HTTP** contract.

---

## Conclusions

1. **Laravel** on **PHP**, **Go**, and **Rust** can share app vocabulary. The runtimes still differ on **GC**, memory safety, concurrency, and deploy shape.
2. Fair comparisons need fair servers: **nginx** + **php-fpm** for **PHP**, release binaries for **Go** and **Rust**, and honest **MySQL** transport notes.
3. Fix error rate before you screenshot **RPS**. Ops failures can look like language wins.
4. For many **CRUD** APIs, **I/O** and query plans dominate. Language choice matters more for concurrency shape, safety needs, and **CPU**-heavy sidecars.
5. Treat the laptop lab as a notebook, not a production ranking.

---

## Demo and open source

Public repo: [https://github.com/myminethealmighty/lab-notes](https://github.com/myminethealmighty/lab-notes)

Suggested name on the machine checkout: `laravel-php-go-rust-lab` (published as **lab-notes**).

Useful paths:

- Apps: [apps/](https://github.com/myminethealmighty/lab-notes/tree/main/apps)
- **k6** scripts: [benchmarks/k6](https://github.com/myminethealmighty/lab-notes/tree/main/benchmarks/k6)
- Sample exports: [benchmarks/samples](https://github.com/myminethealmighty/lab-notes/tree/main/benchmarks/samples)
- Monitoring Compose: [monitoring/](https://github.com/myminethealmighty/lab-notes/tree/main/monitoring)

---

## References

1. **Laravel** docs — https://laravel.com/docs
2. **Laravel** blog (search Laravel **Go** / **Rust** betas) — https://blog.laravel.com
3. **Laravel** for **Go** — https://go.laravel.com
4. A Tour of **Go** — https://go.dev/tour/
5. The **Rust** Programming Language (The Book) — https://doc.rust-lang.org/book/
6. **PHP** **php-fpm** — https://www.php.net/manual/en/install.fpm.php
7. **k6** docs — https://grafana.com/docs/k6/
8. **Prometheus** docs — https://prometheus.io/docs/
9. **Grafana** docs — https://grafana.com/docs/
10. Lab notes (open source) — https://github.com/myminethealmighty/lab-notes
