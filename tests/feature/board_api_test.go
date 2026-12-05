package feature_test

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/database/seeders"
	"app/models"
	"app/services/board"
	"app/tests"
)

type apiMountainsResponse struct {
	UpdatedAt      string              `json:"updated_at"`
	Stale          bool                `json:"stale"`
	QuestCompleted int                 `json:"quest_completed"`
	Mountains      []board.MountainDTO `json:"mountains"`
}

func TestPublicAPIReturns100MountainsAndDetail(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	for _, s := range seeders.All {
		if err := s.Run(ctx); err != nil {
			t.Fatalf("run seeder %s: %v", s.Name, err)
		}
	}

	res := client.Get("/api/mountains").AssertOK()
	var payload apiMountainsResponse
	if err := json.Unmarshal([]byte(res.Body), &payload); err != nil {
		t.Fatalf("decode /api/mountains: %v", err)
	}
	if len(payload.Mountains) != 100 {
		t.Fatalf("want 100 mountains, got %d", len(payload.Mountains))
	}
	if payload.UpdatedAt == "" {
		t.Fatal("expected non-empty updated_at")
	}

	firstID := payload.Mountains[0].ID
	client.Get(fmt.Sprintf("/api/mountains/%d", firstID)).AssertOK()
	client.Get("/api/mountains/999999").AssertNotFound()

	// Verify cache invalidation reflects a newly inserted snapshot.
	snap := models.ForecastSnapshot{
		MountainID:     firstID,
		FetchedAt:      time.Now().UTC(),
		TempC:          9.9,
		WindSpeedMS:    3.1,
		FreezingLevelM: 3200,
		WeatherCode:    0,
	}
	if err := model.Create(ctx, &snap); err != nil {
		t.Fatalf("create snapshot: %v", err)
	}
	if err := board.InvalidateCache(ctx); err != nil {
		t.Fatalf("invalidate cache: %v", err)
	}

	res2 := client.Get("/api/mountains").AssertOK()
	var payload2 apiMountainsResponse
	if err := json.Unmarshal([]byte(res2.Body), &payload2); err != nil {
		t.Fatalf("decode /api/mountains after invalidation: %v", err)
	}
	if payload2.Mountains[0].LatestSnapshot == nil || payload2.Mountains[0].LatestSnapshot.TempC != 9.9 {
		t.Fatalf("expected updated snapshot temp 9.9, got %+v", payload2.Mountains[0].LatestSnapshot)
	}
}
