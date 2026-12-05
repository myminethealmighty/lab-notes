package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/benchmark"
	"app/handlers/customers"
	"app/handlers/health"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/health", health.Show)

	route.Get("/customers/search", customers.Search)
	route.Get("/customers", customers.Index)
	route.Post("/customers", customers.Store)
	route.Get("/customers/{customer}", customers.Show)
	route.Put("/customers/{customer}", customers.Update)
	route.Delete("/customers/{customer}", customers.Destroy)

	route.Get("/benchmark/cpu", benchmark.CPU)
	route.Get("/benchmark/json", benchmark.JSON)
	route.Get("/benchmark/cache", benchmark.Cache)
}
