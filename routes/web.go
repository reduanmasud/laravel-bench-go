package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/completions"
	"app/handlers/home"
	"app/handlers/todos"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Show)

	route.Get("/todos", todos.Index)
	route.Post("/todos", todos.Store)
	route.Delete("/todos/{todo}", todos.Destroy)
	route.Post("/todos/{todo}/completion", completions.Store)
	route.Delete("/todos/{todo}/completion", completions.Destroy)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
