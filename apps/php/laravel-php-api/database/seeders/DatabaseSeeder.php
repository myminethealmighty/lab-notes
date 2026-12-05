<?php

namespace Database\Seeders;

use App\Models\Customer;
use App\Models\User;
use Illuminate\Database\Console\Seeds\WithoutModelEvents;
use Illuminate\Database\Seeder;

class DatabaseSeeder extends Seeder
{
    use WithoutModelEvents;

    public function run(): void
    {
        User::factory()->create([
            'name' => 'Test User',
            'email' => 'test@example.com',
        ]);

        $count = max(1, (int) env('SEED_CUSTOMERS', 1000));

        for ($i = 1; $i <= $count; $i++) {
            Customer::factory()->create([
                'email' => 'customer'.$i.'@example.test',
                'name' => 'Customer '.$i,
                'status' => $i % 5 === 0 ? 'inactive' : 'active',
            ]);
        }
    }
}
