# Under the Hood: Laravel APIs on **PHP**, **Go**, and **Rust**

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

**PHP** often frees memory as a request ends (reference counting, plus a cycle collector). That fits **php-fpm**: build a request, finish it, repeat.

**Go** keeps a concurrent **GC** in a long-lived process. That design fits servers. Under a hard latency goal, **GC** cost still matters.

**Rust** does not ship a tracing **GC** for normal app memory. Ownership and borrowing catch many use-after-free bugs at compile time. You can still waste **RAM**. You cannot keep dangling pointers as casually as unmanaged **C**.

For simple **CRUD** over **MySQL**, **GC** policy is rarely the first dial. For a long-lived service that allocates under burst, it becomes part of the design.

---

## Concurrency

| Topic | **PHP** (common deploy) | **Go** | **Rust** |
|-------|-------------------------|--------|----------|
| Overlap model | Many workers; one request per worker | Goroutines + scheduler | Threads and/or async (**Tokio** and friends) |
| Scale lever | `pm.max_children` and pool size | Tasks inside one process | Tasks inside one process + type rules |
| Learning cost | Familiar for **Laravel** teams | Moderate | Higher (ownership + async) |

Concurrency means overlapping work. Parallelism means many cores run at once.

**Go** made goroutines the product. Many connections waiting on **I/O** is the core pitch.

**Rust** can reach a similar many-tasks model. The type system tries to stop unsafe shared mutation. The learning curve is real.

**PHP** in production is still mostly **php-fpm**. Overlap comes from more workers. Async **PHP** exists. Most **Laravel** apps do not deploy it tomorrow morning. Queues move work. They are not the same as one process with thousands of sockets.

When a hot API path moves to **Go** or **Rust**, scale starts to mean “how the runtime multiplexes **I/O**,” not only “how many **FPM** workers.”

---

## Process model and ops surprises

An **FPM** pool of *N* workers is roughly *N* copies of warm framework state (**OPcache** helps). A **Go** or **Rust** server is usually one long-lived process with a connection pool.

In the local lab, that difference showed up as an ops failure first. Many **FPM** workers opened many short **TCP** connections to **MySQL**. Ephemeral ports ran out (`Can't assign requested address`). **Go** and **Rust** on the same machine, pooling inside one process, did not hit that failure. The **PHP** fix was a **MySQL** unix socket. That is a process-model lesson, not proof that “**PHP** cannot search.”

Most **Laravel** APIs are **I/O**-bound: wait on **MySQL**, **Redis**, or **HTTP**. The query plan often beats the language debate. **CPU**-bound work (crypto, image pipelines, heavy scoring) is where **Rust** and **Go** often earn a sidecar role. A hybrid is normal: **Laravel** on **PHP** for the product surface; **Go** or **Rust** for a hot loop.

---

## Deploy shape

| Topic | **PHP** | **Go** | **Rust** |
|-------|---------|--------|----------|
| What you ship | Source + **Composer** vendor + **FPM** + web server | Native binary (`go build`) | Native binary (`cargo build --release`) |
| App process | **php-fpm** + **nginx** / Apache (common) | One `serve` process | One `serve` process |
| Caveat | More moving parts at the app tier | Still need **DB**, **Redis**, config, migrations | Debug builds are not fair; use `--release` |

“Single binary” means fewer moving parts in the app process. It is not a free lunch. You still need data stores, certificates, and config.

---

## Throughput vs latency

**Throughput** is how many requests finish per second (**RPS**).  
**Latency** is how long one request takes.  
You can raise **RPS** while **p95** gets worse. For API work, **MySQL** and **Redis** often dominate both.

---

## Local lab: same Customer API

The lab runs the same Customer API on **Laravel** **PHP**, **Laravel** **Go**, and **Laravel** **Rust**.

Shared routes: `/health`, customers, search, and a few benchmark endpoints. **Redis** on. Debug off. Small seeded customer dataset. Load tool: **k6**.

**PHP** used **nginx** + **php-fpm** (not `artisan serve`). **Go** and **Rust** used release binaries. **PHP** and **Rust** used a **MySQL** unix socket. **Go** stayed on **TCP** because that beta **MySQL** driver hardcodes **TCP**. No **Octane**. Local laptop only.

### Lab health check

[[IMG:apps-health.png]]

*Photo — All three lab apps answer `/health` on ports 8001 (**PHP**), 8002 (**Go**), and 8003 (**Rust**). Each response shows `status: ok` and `database: ok`.*

### Fair load (lighter traffic)

| Runtime | **RPS** | err | p50 ms | p90 ms | p95 ms |
|---------|---------|-----|--------|--------|--------|
| **PHP** | 197.93 | 0% | 5.42 | 8.69 | 9.74 |
| **Go** | 209.88 | 0% | 1.82 | 4.16 | 4.87 |
| **Rust** | 212.31 | 0% | 1.37 | 3.03 | 3.73 |

[[IMG:fair-load-table.png]]

*Photo — Fair load summary from **k6** JSON. The three stacks sit in a tight **RPS** band under lighter traffic. Error rate is 0% for all three.*

### Fair stress (heavier traffic)

| Runtime | **RPS** | err | p50 ms | p90 ms | p95 ms |
|---------|---------|-----|--------|--------|--------|
| **PHP** | 1268.03 | 0% | 2.87 | 6.04 | 9.10 |
| **Go** | 1373.14 | 0% | 1.37 | 3.02 | 3.63 |
| **Rust** | 1407.80 | 0% | 0.89 | 1.75 | 2.10 |

[[IMG:fair-stress-table.png]]

*Photo — Fair stress summary from **k6** JSON. Zero errors. **Rust** leads on **RPS** and tail latency in this laptop pass. Numbers are preliminary.*

Two ops notes matter more than the ranking:

1. A **Rust** debug build is not fair next to a release binary. Stress **p95** moved from 13.55 ms (debug) to 2.10 ms (`--release`).
2. A mid-pass **PHP** run with about 27% errors was **MySQL** **TCP** ephemeral-port exhaustion, not a broken search query.

### Host monitoring

Host charts used **Prometheus**, **Grafana**, **cAdvisor**, and **node exporter**. They watch the machine. They do not replace **k6** for API **RPS**. App `/metrics` scrapes can return **404** until exporters exist. That is expected in this setup.

[[IMG:grafana-home.png]]

*Photo — **Grafana** home after the Compose monitoring stack is up. A data source and first dashboard step show as complete.*

[[IMG:prometheus-targets.png]]

*Photo — **Prometheus** scrape targets for the lab. **cadvisor**, **node**, and **prometheus** are **UP**. App `:8001–8003/metrics` targets are **DOWN** with **404** until app exporters exist. Label: `lab=laravel-php-go-rust-lab`.*

---

## When to stay, when to switch

Stay on **Laravel** **PHP** when the product is a **Laravel** product: admin UI, domain workflows, the package ecosystem, and a team that already ships **PHP** well. About **1268** **RPS** at **0%** errors behind **nginx** and **php-fpm** on a laptop is not a crisis. Benchmarking `artisan serve` is.

Reach for **Laravel** **Go** when you want **Laravel**-shaped handlers, goroutine concurrency, and a single binary — and you accept a younger stack (and, today, **TCP** **MySQL** in that driver).

Reach for **Laravel** **Rust** when tail latency and **CPU**-bound request work matter, and the team can learn ownership and async. Always measure `--release` builds.

The hybrid path is still common: keep **PHP** for the monolith surface; move a hot read or compute path to **Go** or **Rust** behind the same **HTTP** contract; share data with care; put a real reverse proxy in front; let measurements decide.

---

## Conclusions

1. **Laravel** on **PHP**, **Go**, and **Rust** can share app vocabulary. The runtimes still differ on **GC**, memory safety, concurrency, and deploy shape.
2. Fair comparisons need fair servers: **nginx** + **php-fpm** for **PHP**, release binaries for **Go** and **Rust**, and honest **MySQL** transport notes.
3. Fix error rate before you screenshot **RPS**. Ops failures (ports, sockets, debug builds) can look like language wins.
4. For many **CRUD** APIs, **I/O** and query plans dominate. Language choice matters more for concurrency shape, safety needs, and **CPU**-heavy sidecars.
5. Treat the laptop lab as a notebook, not a production ranking.

---

## Demo and open source

The lab code (Customer API apps, shared schema notes, **k6** scripts, and monitoring Compose files) is being prepared for a public GitHub repo.

**Suggested repo name:** `laravel-php-go-rust-lab`  
**Public repo link:** coming soon (link will be added here when the repo is public).

Until then, treat this article’s lab section as methodology and preliminary numbers only.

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
