use std::time::Instant;

use laravel::cache;
use laravel::prelude::*;
use laravel::redis;
use serde_json::json;

pub async fn cpu() -> Json<serde_json::Value> {
    let limit = 100_000;
    let started = Instant::now();
    let primes = count_primes(limit);
    let elapsed_ms = started.elapsed().as_secs_f64() * 1000.0;

    Json(json!({
        "runtime": "rust",
        "operation": "count_primes",
        "limit": limit,
        "primes": primes,
        "elapsed_ms": (elapsed_ms * 1000.0).round() / 1000.0,
    }))
}

pub async fn json_payload() -> Json<serde_json::Value> {
    let mut items = Vec::with_capacity(1000);
    for i in 1..=1000 {
        items.push(json!({
            "id": i,
            "name": format!("Item {i}"),
            "email": format!("item{i}@example.test"),
            "score": i % 100,
            "active": i % 2 == 0,
            "tags": ["lab", "benchmark", "rust"],
        }));
    }

    Json(json!({
        "runtime": "rust",
        "count": items.len(),
        "items": items,
    }))
}

pub async fn cache_bench() -> Json<serde_json::Value> {
    let payload = json!({
        "runtime": "rust",
        "message": "cached customer count snapshot",
        "generated_at": laravel::now().to_string(),
    });

    let redis_ok = redis::get("benchmark:cache:ping").await.is_ok();
    if !redis_ok {
        return Json(json!({
            "backend": "stub",
            "redis_available": false,
            "cached": false,
            "message": "Redis not available; returning stub response",
            "value": payload,
        }));
    }

    let key = "benchmark:cache:rust";
    let store = match cache::store("redis") {
        Ok(store) => store,
        Err(err) => {
            return Json(json!({
                "backend": "stub",
                "redis_available": false,
                "cached": false,
                "message": "Redis not available; returning stub response",
                "error": err.to_string(),
                "value": payload,
            }));
        }
    };

    let hit = store.has(key).await.unwrap_or(false);
    let value: serde_json::Value = match store
        .remember(key, 60.seconds(), async || Ok(payload.clone()))
        .await
    {
        Ok(value) => value,
        Err(err) => {
            return Json(json!({
                "backend": "stub",
                "redis_available": false,
                "cached": false,
                "message": "Redis not available; returning stub response",
                "error": err.to_string(),
                "value": payload,
            }));
        }
    };

    Json(json!({
        "backend": "redis",
        "redis_available": true,
        "cached": hit,
        "value": value,
    }))
}

fn count_primes(limit: usize) -> usize {
    if limit < 2 {
        return 0;
    }
    let mut sieve = vec![true; limit + 1];
    sieve[0] = false;
    sieve[1] = false;
    let mut i = 2;
    while i * i <= limit {
        if sieve[i] {
            let mut j = i * i;
            while j <= limit {
                sieve[j] = false;
                j += i;
            }
        }
        i += 1;
    }
    sieve.into_iter().filter(|v| *v).count()
}
