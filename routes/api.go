package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/health"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/health", health.Show).Name("api.health")
	route.Get("/version", func(*web.Request) *web.Response {
		return web.JSON(map[string]string{
			"app":     "ZaaS",
			"laravel": laravel.Version,
		})
	}).Name("api.version")
}
