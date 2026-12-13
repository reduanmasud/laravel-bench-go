package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/bench"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/plaintext", bench.Plaintext)
	route.Get("/json", bench.JSON)
	route.Get("/db", bench.DB)
	route.Get("/queries", bench.Queries)
	route.Get("/worlds", bench.Worlds)
}
