package admin

import (
	"errors"
	"io/fs"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/docs"
)

type docsQuery struct {
	Doc string `json:"doc"`
}

// IndexDocs renders the embedded read-only design documentation viewer.
func IndexDocs(r *web.Request) *web.Response {
	var q docsQuery
	if err := r.QueryInto(&q); err != nil {
		return web.Fail(err)
	}

	entries, err := docs.List()
	if err != nil {
		return web.Fail(err)
	}

	view, err := docs.Render(q.Doc)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	return inertia.Render("Admin/Docs", inertia.Props{
		"title":      "Design Docs",
		"entries":    entries,
		"active_doc": view,
	})
}
