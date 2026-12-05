package benchmark

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/redis"
	"go.laravel.com/web"
)

func CPU(r *web.Request) *web.Response {
	limit := 100_000
	started := time.Now()
	primes := countPrimes(limit)
	elapsedMs := float64(time.Since(started).Microseconds()) / 1000.0

	return web.JSON(map[string]any{
		"runtime":    "go",
		"operation":  "count_primes",
		"limit":      limit,
		"primes":     primes,
		"elapsed_ms": elapsedMs,
	})
}

func JSON(r *web.Request) *web.Response {
	items := make([]map[string]any, 0, 1000)
	for i := 1; i <= 1000; i++ {
		items = append(items, map[string]any{
			"id":     i,
			"name":   fmt.Sprintf("Item %d", i),
			"email":  fmt.Sprintf("item%d@example.test", i),
			"score":  i % 100,
			"active": i%2 == 0,
			"tags":   []string{"lab", "benchmark", "go"},
		})
	}

	return web.JSON(map[string]any{
		"runtime": "go",
		"count":   len(items),
		"items":   items,
	})
}

func Cache(r *web.Request) *web.Response {
	payload := map[string]any{
		"runtime":      "go",
		"message":      "cached customer count snapshot",
		"generated_at": time.Now().UTC().Format(time.RFC3339),
	}

	client := redis.Connection(r, "default")
	if err := client.Ping(r).Err(); err != nil {
		return stubCache(payload, err)
	}

	key := "benchmark:cache:go"
	store := cache.Use("redis")
	hit, err := store.Has(r, key)
	if err != nil {
		return stubCache(payload, err)
	}

	value, err := store.Remember(r, key, time.Minute, func(ctx context.Context) (map[string]any, error) {
		return payload, nil
	})
	if err != nil {
		return stubCache(payload, err)
	}

	return web.JSON(map[string]any{
		"backend":         "redis",
		"redis_available": true,
		"cached":          hit,
		"value":           value,
	})
}

func stubCache(payload map[string]any, err error) *web.Response {
	return web.JSON(map[string]any{
		"backend":         "stub",
		"redis_available": false,
		"cached":          false,
		"message":         "Redis not available; returning stub response",
		"error":           err.Error(),
		"value":           payload,
	})
}

func countPrimes(limit int) int {
	if limit < 2 {
		return 0
	}
	sieve := make([]bool, limit+1)
	for i := range sieve {
		sieve[i] = true
	}
	sieve[0], sieve[1] = false, false
	for i := 2; i*i <= limit; i++ {
		if sieve[i] {
			for j := i * i; j <= limit; j += i {
				sieve[j] = false
			}
		}
	}
	count := 0
	for _, ok := range sieve {
		if ok {
			count++
		}
	}
	return count
}
