// Package api serves the public JSON API for Hyaku-meizan Board.
package api

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/services/board"
)

// MountainsIndex returns the cached 100-mountain board payload as JSON.
func MountainsIndex(r *web.Request) *web.Response {
	payload, err := board.LoadPayload(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(payload)
}

// MountainShow returns a single mountain's full detail as JSON.
func MountainShow(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	dto, err := board.LoadMountainDetail(r, id)
	if err != nil {
		var notFound *db.NotFoundError
		if errors.As(err, &notFound) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.JSON(dto)
}
