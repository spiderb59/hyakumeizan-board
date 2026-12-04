// Package board serves the public Hyaku-meizan conditions board.
package board

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Index renders the Hyaku-meizan Board page with eager-loaded latest weather snapshots.
func Index(r *web.Request) *web.Response {
	mountains, err := model.Query[models.Mountain]().
		With("latest_snapshot").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Board", inertia.Props{
		"title":     "Hyaku-meizan Board",
		"mountains": mountains,
	})
}
