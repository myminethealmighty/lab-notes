<?php

namespace Database\Factories;

use App\Models\Customer;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends Factory<Customer>
 */
class CustomerFactory extends Factory
{
    protected $model = Customer::class;

    public function definition(): array
    {
        return [
            'name' => fake()->name(),
            'email' => fake()->unique()->safeEmail(),
            'phone' => fake()->optional()->numerify('+95 9########'),
            'company' => fake()->optional()->company(),
            'city' => fake()->optional()->city(),
            'country' => fake()->optional()->country(),
            'status' => fake()->randomElement(['active', 'inactive']),
            'notes' => fake()->optional()->sentence(),
        ];
    }
}
