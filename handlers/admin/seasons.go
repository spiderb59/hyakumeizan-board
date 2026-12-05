package admin

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/board"
)

// UpdateSeasonWindowInput validates partial updates without clearing omitted fields.
type UpdateSeasonWindowInput struct {
	TypicalStart    validation.Sometimes[string] `json:"typical_start"`
	TypicalEnd      validation.Sometimes[string] `json:"typical_end"`
	WinterClosed    validation.Sometimes[bool]   `json:"winter_closed"`
	Restricted      validation.Sometimes[bool]   `json:"restricted"`
	RestrictionNote validation.Sometimes[string] `json:"restriction_note"`
	OfficialURL     validation.Sometimes[string] `json:"official_url"`
}

// Rules defines validation constraints for UpdateSeasonWindowInput.
func (f *UpdateSeasonWindowInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TypicalStart, rule.Min(5), rule.Max(5)),
		rule.Field(&f.TypicalEnd, rule.Min(5), rule.Max(5)),
		rule.Field(&f.OfficialURL, rule.URL),
	)
}

// IndexSeasonWindows renders all 100 curated season windows for editing.
func IndexSeasonWindows(r *web.Request) *web.Response {
	mountains, err := model.Query[models.Mountain]().
		With("season_window").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/SeasonWindows", inertia.Props{
		"title":     "Season Windows",
		"mountains": mountains,
	})
}

// UpdateSeasonWindow applies only fields present in the request and invalidates the board cache.
func UpdateSeasonWindow(r *web.Request) *web.Response {
	w, err := model.FromRoute[models.SeasonWindow](r, "id")
	if err != nil {
		return web.Fail(err)
	}

	var form UpdateSeasonWindowInput
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if form.TypicalStart.Present {
		w.TypicalStart = form.TypicalStart.Value
	}
	if form.TypicalEnd.Present {
		w.TypicalEnd = form.TypicalEnd.Value
	}
	if form.WinterClosed.Present {
		w.WinterClosed = form.WinterClosed.Value
	}
	if form.Restricted.Present {
		w.Restricted = form.Restricted.Value
	}
	if form.RestrictionNote.Present {
		w.RestrictionNote = form.RestrictionNote.Value
	}
	if form.OfficialURL.Present {
		w.OfficialURL = form.OfficialURL.Value
	}

	if err := model.Save(r, &w); err != nil {
		return web.Fail(err)
	}
	_ = board.InvalidateCache(r)

	return web.Redirect("/admin/season-windows").With("status", "Season window updated.")
}
