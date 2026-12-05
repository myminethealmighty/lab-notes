<?php

use App\Http\Controllers\BenchmarkController;
use App\Http\Controllers\CustomerController;
use App\Http\Controllers\HealthController;
use Illuminate\Support\Facades\Route;

Route::get('/health', HealthController::class);

Route::get('/customers/search', [CustomerController::class, 'search']);
Route::get('/customers', [CustomerController::class, 'index']);
Route::post('/customers', [CustomerController::class, 'store']);
Route::get('/customers/{customer}', [CustomerController::class, 'show']);
Route::put('/customers/{customer}', [CustomerController::class, 'update']);
Route::delete('/customers/{customer}', [CustomerController::class, 'destroy']);

Route::get('/benchmark/cpu', [BenchmarkController::class, 'cpu']);
Route::get('/benchmark/json', [BenchmarkController::class, 'json']);
Route::get('/benchmark/cache', [BenchmarkController::class, 'cache']);
