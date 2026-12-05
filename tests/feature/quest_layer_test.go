package feature_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"app/database/seeders"
	"app/tests"
)

type questBoardResponse struct {
	QuestCompleted int `json:"quest_completed"`
	Mountains      []struct {
		ID     int64  `json:"id"`
		NameEN string `json:"name_en"`
		Climb  *struct {
			ClimbedAt    string `json:"climbed_at"`
			SpotGuideURL string `json:"spot_guide_url"`
			VideoURL     string `json:"video_url"`
		} `json:"climb"`
	} `json:"mountains"`
}

func TestQuestLayerSeedsOdaigaharaAndExposesInBoardAndAPI(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	for _, s := range seeders.All {
		if err := s.Run(ctx); err != nil {
			t.Fatalf("run seeder %s: %v", s.Name, err)
		}
	}

	client.Get("/").
		AssertOK().
		AssertInertia("Board").
		AssertProp("quest_completed", 1)

	res := client.Get("/api/mountains").AssertOK()
	var payload questBoardResponse
	if err := json.Unmarshal([]byte(res.Body), &payload); err != nil {
		t.Fatalf("decode /api/mountains: %v", err)
	}
	if payload.QuestCompleted != 1 {
		t.Fatalf("want quest_completed 1, got %d", payload.QuestCompleted)
	}

	var odaID int64
	for _, m := range payload.Mountains {
		if m.NameEN == "Odaigahara" {
			odaID = m.ID
			if m.Climb == nil || m.Climb.SpotGuideURL == "" {
				t.Fatalf("expected Odaigahara climb with spot_guide_url, got %+v", m.Climb)
			}
		}
	}
	if odaID == 0 {
		t.Fatal("Odaigahara not found in payload")
	}

	client.Get(fmt.Sprintf("/api/mountains/%d", odaID)).AssertOK()
}
