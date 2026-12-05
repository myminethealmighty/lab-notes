# Shared database contract

All three lab apps use **MySQL 9.x** (utf8mb4) with identical `customers` columns and API field sets.

## Databases

| App | Database name | `DATABASE_URL` / env |
|-----|---------------|----------------------|
| PHP | `lab_perf_php` | `DB_CONNECTION=mysql`, `DB_HOST=127.0.0.1`, `DB_PORT=3306`, `DB_DATABASE=lab_perf_php`, `DB_USERNAME=root`, `DB_PASSWORD=`, **`DB_SOCKET=/tmp/mysql.sock`** (unix socket) |
| Go | `lab_perf_go` | `DATABASE_URL=mysql://root@127.0.0.1:3306/lab_perf_go` + driver `go.laravel.com/db/mysql` — **TCP only**: `go.laravel.com/db/mysql` `Open()` hardcodes `config.Net = "tcp"` (v0.2.0), so unix socket is not supported without forking the driver |
| Rust | `lab_perf_rust` | `DB_CONNECTION=mysql` + `ConnectionConfig::mysql(MySqlConnectOptions::…socket("/tmp/mysql.sock"))` / `DATABASE_URL=…?socket=/tmp/mysql.sock` + feature `database-mysql` |

Separate DBs keep concurrent benchmarks from colliding; schema and seed counts stay identical.

## Driver packages

| Runtime | Change from scaffold default |
|---------|------------------------------|
| PHP | Already MySQL (`pdo_mysql`) |
| Go | Swap `postgres.Driver` → `mysql.Driver` (`go.laravel.com/db/mysql`) in `bootstrap/app.go` |
| Rust | Swap `database-postgres` → `database-mysql` in `Cargo.toml`; update `src/config/database.rs` connection name |

## Seed sizes

| Profile | Customers | When |
|---------|-----------|------|
| **local smoke** (default) | **1,000** | First migrate/seed locally |
| staging | 10,000 | Optional before medium k6 runs |
| production target | **100,000** | Documented only; do not run until disk/RAM headroom checked |

See `schema.sql` and `SEED.md`.

## Start MySQL / Redis

```bash
# MySQL (Homebrew service already responding on this host)
mysqladmin ping -h127.0.0.1 -uroot

mysql -uroot -e "CREATE DATABASE IF NOT EXISTS lab_perf_php CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE DATABASE IF NOT EXISTS lab_perf_go CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE DATABASE IF NOT EXISTS lab_perf_rust CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"

# Redis (optional; benchmark/cache stubs without it)
# brew install redis && brew services start redis
```

Docker is optional here while local MySQL is up.
