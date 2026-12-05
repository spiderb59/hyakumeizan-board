// Package routes defines web, API, and broadcast routes.
package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/api"
)

// API registers JSON API routes.
func API(route *routing.Router, _ *config.Config) {
	route.Get("/version", version)
	route.Get("/mountains", api.MountainsIndex)
	route.Get("/mountains/{id}", api.MountainShow)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
