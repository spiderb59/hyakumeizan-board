package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/handlers/board"
)

// Web registers web routes for the Hyaku-meizan Board and Admin panel.
func Web(route *routing.Router, _ *config.Config) {
	route.Get("/", board.Index)

	route.Get("/admin/login", admin.ShowLogin).Name("login")
	route.Post("/admin/login", admin.StoreLogin)

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/admin/logout", admin.DestroySession)
		route.Get("/admin/season-windows", admin.IndexSeasonWindows)
		route.Patch("/admin/season-windows/{id}", admin.UpdateSeasonWindow)
		route.Get("/admin/climbs", admin.IndexClimbs)
		route.Post("/admin/climbs", admin.StoreClimb)
		route.Delete("/admin/climbs/{id}", admin.DestroyClimb)
		route.Get("/admin/ingestion", admin.IndexIngestion)
		route.Post("/admin/ingestion/refresh", admin.TriggerRefresh)
		route.Get("/admin/docs", admin.IndexDocs)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
