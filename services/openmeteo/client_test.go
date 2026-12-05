package openmeteo_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"app/models"
	"app/services/openmeteo"
)

func TestParseResponseGoldenFixture(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "tests", "fixtures", "openmeteo_batch.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	mountains := []models.Mountain{
		{ID: 90, NameEN: "Odaigahara", ElevationM: 1695, Lat: 34.1833, Lon: 136.1000},
		{ID: 38, NameEN: "Mount Fuji", ElevationM: 3776, Lat: 35.3606, Lon: 138.7274},
	}

	now := time.Date(2026, 12, 5, 9, 0, 0, 0, time.FixedZone("JST", 9*3600))
	snaps, err := openmeteo.ParseResponse(raw, mountains, now)
	if err != nil {
		t.Fatalf("ParseResponse: %v", err)
	}
	if len(snaps) != 2 {
		t.Fatalf("want 2 snapshots, got %d", len(snaps))
	}

	oda := snaps[0]
	if oda.MountainID != 90 || oda.TempC != 3.5 || oda.WindSpeedMS != 8.5 || oda.FreezingLevelM != 2100 {
		t.Fatalf("unexpected Odaigahara snapshot: %+v", oda)
	}
	if oda.WindGustMS != 13.0 || oda.Wind700hPaMS != 14.0 || oda.SnowDepthCM != 2.0 {
		t.Fatalf("unexpected Odaigahara extended fields: %+v", oda)
	}
	if oda.WeekendPayloadJSON == "" {
		t.Fatal("expected non-empty WeekendPayloadJSON")
	}

	fuji := snaps[1]
	if fuji.MountainID != 38 || fuji.WeatherCode != 71 || fuji.FreezingLevelM != 1400 {
		t.Fatalf("unexpected Fuji snapshot: %+v", fuji)
	}
}

func TestHTTPClientBatchesWithElevationAndJMASeamless(t *testing.T) {
	fixture, err := os.ReadFile(filepath.Join("..", "..", "tests", "fixtures", "openmeteo_batch.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := openmeteo.NewHTTPClient(srv.URL, srv.Client())
	mountains := []models.Mountain{
		{ID: 90, NameEN: "Odaigahara", ElevationM: 1695, Lat: 34.1833, Lon: 136.1000},
		{ID: 38, NameEN: "Mount Fuji", ElevationM: 3776, Lat: 35.3606, Lon: 138.7274},
	}

	snaps, err := client.FetchBatch(context.Background(), mountains)
	if err != nil {
		t.Fatalf("FetchBatch: %v", err)
	}
	if len(snaps) != 2 {
		t.Fatalf("want 2 snapshots, got %d", len(snaps))
	}

	for _, want := range []string{
		"models=jma_seamless",
		"elevation=1695%2C3776",
		"freezing_level_height",
		"wind_speed_700hPa",
	} {
		if !strings.Contains(capturedQuery, want) {
			t.Errorf("query %q missing %q", capturedQuery, want)
		}
	}
}

func FuzzParseResponse(f *testing.F) {
	if raw, err := os.ReadFile(filepath.Join("..", "..", "tests", "fixtures", "openmeteo_batch.json")); err == nil {
		f.Add(raw)
	}
	f.Add([]byte(`{}`))
	f.Add([]byte(`[]`))
	f.Add([]byte(`{"hourly":{"time":["2026-12-05T09:00"]}}`))

	mountains := []models.Mountain{{ID: 1, NameEN: "Test", ElevationM: 1500}}
	now := time.Date(2026, 12, 5, 9, 0, 0, 0, time.UTC)

	f.Fuzz(func(_ *testing.T, data []byte) {
		_, _ = openmeteo.ParseResponse(data, mountains, now)
	})
}
