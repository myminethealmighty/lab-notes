# Customer seed plan

## Fields (identical across PHP / Go / Rust)

| Column | Type | Notes |
|--------|------|-------|
| id | bigint PK | auto-increment |
| name | string 255 | required |
| email | string 255 unique | required |
| phone | string 50 nullable | |
| company | string 255 nullable | |
| city | string 100 nullable | |
| country | string 100 nullable | |
| status | string 20 | `active` or `inactive` |
| notes | text nullable | max 5000 on write |
| created_at / updated_at | timestamp | |

## Counts

| Env var / profile | Count | Command hint |
|-------------------|-------|--------------|
| smoke (default) | 1_000 | seeders run with this count |
| `SEED_CUSTOMERS=10000` | 10_000 | medium |
| `SEED_CUSTOMERS=100000` | 100_000 | production-scale target — **do not run on first pass** |

Emails: `customer{n}@example.test` for stable search fixtures (`customer1@…`, etc.).

## API contract (same routes, no `/api` prefix)

| Method | Path | Behavior |
|--------|------|----------|
| GET | `/customers` | paginate `page`, `per_page` (default 15, max 100), order by `id` |
| GET | `/customers/search` | `q` required; match name/email/company/city (case-insensitive LIKE) |
| GET | `/customers/{id}` | single customer |
| POST | `/customers` | create |
| PUT | `/customers/{id}` | full update |
| DELETE | `/customers/{id}` | delete → `{ "deleted": true }` |
| GET | `/benchmark/cpu` | fixed CPU work + timing |
| GET | `/benchmark/json` | fixed 1000-object payload |
| GET | `/benchmark/cache` | Redis if up; else explicit stub JSON |
| GET | `/health` | `{ status, runtime, database }` |
