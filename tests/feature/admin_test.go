package feature_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/database/seeders"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestAdminRoutesRequireAuthentication(t *testing.T) {
	client := tests.New(t)

	for _, path := range []string{
		"/admin/season-windows",
		"/admin/climbs",
		"/admin/ingestion",
		"/admin/docs",
	} {
		client.Get(path).AssertRedirect("/admin/login")
	}
}

func TestAdminLoginAndLogout(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	hashed, err := hash.Make(ctx, "secret-password")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	user, err := factories.User.Create(ctx, func(u *models.User) {
		u.Email = "admin@hyakumeizan.local"
		u.Password = hashed
	})
	if err != nil {
		t.Fatalf("create admin user: %v", err)
	}

	client.Get("/admin/login").AssertOK().AssertInertia("Admin/Login")
	client.PostJSON("/admin/login", map[string]any{
		"email":    user.Email,
		"password": "secret-password",
	}).AssertRedirect("/admin/season-windows")

	client.Get("/admin/season-windows").AssertOK().AssertInertia("Admin/SeasonWindows")
	client.Post("/admin/logout", nil).AssertRedirect("/admin/login")
	client.Get("/admin/season-windows").AssertRedirect("/admin/login")
}

func TestAdminSeasonWindowPatchPreservesOmittedFields(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	for _, s := range seeders.All {
		if err := s.Run(ctx); err != nil {
			t.Fatalf("run seeder: %v", err)
		}
	}

	admin, err := factories.User.Create(ctx)
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	client = client.ActingAs(&admin)

	w, err := model.Query[models.SeasonWindow]().OrderBy("id").First(ctx)
	if err != nil {
		t.Fatalf("load season window: %v", err)
	}
	origURL := w.OfficialURL

	// Populate cache first.
	client.Get("/api/mountains").AssertOK()

	// Omit official_url in PATCH — must preserve origURL (absent-input guard).
	client.PatchJSON(fmt.Sprintf("/admin/season-windows/%d", w.ID), map[string]any{
		"restricted":       true,
		"restriction_note": "Trail repair notice",
	}).AssertRedirect("/admin/season-windows")

	updated, err := model.Find[models.SeasonWindow](ctx, w.ID)
	if err != nil {
		t.Fatalf("reload season window: %v", err)
	}
	if !updated.Restricted || updated.RestrictionNote != "Trail repair notice" {
		t.Fatalf("expected updated restriction, got %+v", updated)
	}
	if updated.OfficialURL != origURL {
		t.Fatalf("expected official_url %q preserved, got %q", origURL, updated.OfficialURL)
	}

	res := client.Get(fmt.Sprintf("/api/mountains/%d", w.MountainID)).AssertOK()
	var detail struct {
		SeasonStatus string `json:"season_status"`
	}
	if err := json.Unmarshal([]byte(res.Body), &detail); err != nil {
		t.Fatalf("decode detail: %v", err)
	}
	if detail.SeasonStatus != "restricted" {
		t.Fatalf("expected cache invalidated and season_status=restricted, got %q", detail.SeasonStatus)
	}
}

func TestAdminClimbsCRUD(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	for _, s := range seeders.All {
		if err := s.Run(ctx); err != nil {
			t.Fatalf("run seeder: %v", err)
		}
	}
	admin, err := factories.User.Create(ctx)
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	client = client.ActingAs(&admin)

	fuji, err := model.Query[models.Mountain]().Where("name_en", "=", "Mount Fuji").First(ctx)
	if err != nil {
		t.Fatalf("find Fuji: %v", err)
	}

	client.PostJSON("/admin/climbs", map[string]any{
		"mountain_id":    fuji.ID,
		"climbed_at":     "2026-08-15",
		"spot_guide_url": "https://travel-transit.com/spots/fuji",
		"video_url":      "https://youtube.com/@travel-transit",
		"notes":          "Yoshida trail summit",
	}).AssertRedirect("/admin/climbs")

	climb, err := model.Query[models.Climb]().Where("mountain_id", "=", fuji.ID).First(ctx)
	if err != nil {
		t.Fatalf("find created climb: %v", err)
	}

	client.Delete(fmt.Sprintf("/admin/climbs/%d", climb.ID)).AssertRedirect("/admin/climbs")
	if _, err := model.Find[models.Climb](ctx, climb.ID); err == nil {
		t.Fatal("expected climb deleted")
	}
}

func TestAdminIngestionManualRefreshDispatchesJobs(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	for _, s := range seeders.All {
		if err := s.Run(ctx); err != nil {
			t.Fatalf("run seeder: %v", err)
		}
	}
	admin, err := factories.User.Create(ctx)
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	client = client.ActingAs(&admin)

	queued := queuetest.New(client)
	client.Get("/admin/ingestion").AssertOK().AssertInertia("Admin/Ingestion")
	client.Post("/admin/ingestion/refresh", nil).AssertRedirect("/admin/ingestion")
	queued.AssertPushedTimes[jobs.RefreshRegionBatch](5)
}

func TestAdminDocsViewerRendersEmbeddedMarkdown(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	admin, err := factories.User.Create(ctx)
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	client = client.ActingAs(&admin)

	client.Get("/admin/docs").
		AssertOK().
		AssertInertia("Admin/Docs")

	client.Get("/admin/docs?doc=architecture/system-architecture.md").
		AssertOK().
		AssertInertia("Admin/Docs").
		AssertProp("active_doc.path", "architecture/system-architecture.md")

	client.Get("/admin/docs?doc=../../etc/passwd").AssertNotFound()
}
