package admin

import (
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/board"
)

// StoreClimbInput validates creating a new quest climb record.
type StoreClimbInput struct {
	MountainID   int64  `json:"mountain_id"`
	ClimbedAt    string `json:"climbed_at"`
	SpotGuideURL string `json:"spot_guide_url"`
	VideoURL     string `json:"video_url"`
	Notes        string `json:"notes"`
}

// Rules defines validation constraints for StoreClimbInput.
func (f *StoreClimbInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MountainID, rule.Required, model.Exists[models.Mountain]()),
		rule.Field(&f.ClimbedAt, rule.Required, rule.Date),
	)
}

// IndexClimbs renders the personal quest log management screen.
func IndexClimbs(r *web.Request) *web.Response {
	climbs, err := model.Query[models.Climb]().
		With("mountain").
		OrderByDesc("climbed_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	mountains, err := model.Query[models.Mountain]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Climbs", inertia.Props{
		"title":     "Climbs Quest Log",
		"climbs":    climbs,
		"mountains": mountains,
	})
}

// StoreClimb creates a climb record and invalidates the board cache.
func StoreClimb(r *web.Request) *web.Response {
	var form StoreClimbInput
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	climbedAt, err := time.Parse("2006-01-02", form.ClimbedAt)
	if err != nil {
		return web.Fail(err)
	}

	climb := models.Climb{
		MountainID:   form.MountainID,
		ClimbedAt:    climbedAt,
		SpotGuideURL: form.SpotGuideURL,
		VideoURL:     form.VideoURL,
		Notes:        form.Notes,
	}
	if err := model.Create(r, &climb); err != nil {
		return web.Fail(err)
	}
	_ = board.InvalidateCache(r)

	return web.Redirect("/admin/climbs").With("status", "Climb logged.")
}

// DestroyClimb deletes a climb record and invalidates the board cache.
func DestroyClimb(r *web.Request) *web.Response {
	climb, err := model.FromRoute[models.Climb](r, "id")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &climb); err != nil {
		return web.Fail(err)
	}
	_ = board.InvalidateCache(r)

	return web.Redirect("/admin/climbs").With("status", "Climb removed.")
}
