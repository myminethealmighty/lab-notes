<?php

namespace App\Http\Controllers;

use Illuminate\Http\JsonResponse;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\Redis;
use Throwable;

class BenchmarkController extends Controller
{
    public function cpu(): JsonResponse
    {
        $limit = 100_000;
        $started = hrtime(true);
        $primes = $this->countPrimes($limit);
        $elapsedMs = (hrtime(true) - $started) / 1_000_000;

        return response()->json([
            'runtime' => 'php',
            'operation' => 'count_primes',
            'limit' => $limit,
            'primes' => $primes,
            'elapsed_ms' => round($elapsedMs, 3),
        ]);
    }

    public function json(): JsonResponse
    {
        $items = [];
        for ($i = 1; $i <= 1000; $i++) {
            $items[] = [
                'id' => $i,
                'name' => 'Item '.$i,
                'email' => 'item'.$i.'@example.test',
                'score' => $i % 100,
                'active' => $i % 2 === 0,
                'tags' => ['lab', 'benchmark', 'php'],
            ];
        }

        return response()->json([
            'runtime' => 'php',
            'count' => count($items),
            'items' => $items,
        ]);
    }

    public function cache(): JsonResponse
    {
        $key = 'benchmark:cache:php';
        $payload = [
            'runtime' => 'php',
            'message' => 'cached customer count snapshot',
            'generated_at' => now()->toIso8601String(),
        ];

        try {
            Redis::connection()->ping();
            $hit = Cache::store('redis')->has($key);
            $value = Cache::store('redis')->remember($key, 60, fn () => $payload);

            return response()->json([
                'backend' => 'redis',
                'redis_available' => true,
                'cached' => $hit,
                'value' => $value,
            ]);
        } catch (Throwable $e) {
            return response()->json([
                'backend' => 'stub',
                'redis_available' => false,
                'cached' => false,
                'message' => 'Redis not available; returning stub response',
                'error' => $e->getMessage(),
                'value' => $payload,
            ]);
        }
    }

    private function countPrimes(int $limit): int
    {
        if ($limit < 2) {
            return 0;
        }

        $sieve = array_fill(0, $limit + 1, true);
        $sieve[0] = false;
        $sieve[1] = false;
        for ($i = 2; $i * $i <= $limit; $i++) {
            if ($sieve[$i]) {
                for ($j = $i * $i; $j <= $limit; $j += $i) {
                    $sieve[$j] = false;
                }
            }
        }

        return count(array_filter($sieve));
    }
}
