// Package board serves the public Hyaku-meizan conditions board.
package board

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	boardsvc "app/services/board"
)

// Index renders the Hyaku-meizan Board page from the cached board payload.
func Index(r *web.Request) *web.Response {
	payload, err := boardsvc.LoadPayload(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Board", inertia.Props{
		"title":           "Hyaku-meizan Board",
		"updated_at":      payload.UpdatedAt,
		"stale":           payload.Stale,
		"quest_completed": payload.QuestCompleted,
		"mountains":       payload.Mountains,
	})
}
