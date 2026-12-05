<?php

namespace App\Http\Controllers;

use Illuminate\Http\JsonResponse;
use Illuminate\Support\Facades\DB;
use Throwable;

class HealthController extends Controller
{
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
}
