package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/board"
)

// Web registers web routes for the Hyaku-meizan Board.
func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", board.Index)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
