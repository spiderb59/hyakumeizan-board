package feature_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/jobs"
	"app/models"
	"app/services"
	"app/services/openmeteo"
	"app/tests"
)

type fakeOpenMeteoClient struct {
	snaps []models.ForecastSnapshot
	err   error
	calls int
}

func (f *fakeOpenMeteoClient) FetchBatch(_ context.Context, _ []models.Mountain) ([]models.ForecastSnapshot, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	return f.snaps, nil
}

func TestWeatherRefreshDispatchesRegionBatchJobs(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	for _, m := range []models.Mountain{
		{NameEN: "Odaigahara", NameJA: "大台ヶ原山", Reading: "おおだいがはらやま", ElevationM: 1695, Lat: 34.18, Lon: 136.10, Prefecture: "Nara", Range: "Kii", Region: "Kansai"},
		{NameEN: "Mount Fuji", NameJA: "富士山", Reading: "ふじさん", ElevationM: 3776, Lat: 35.36, Lon: 138.73, Prefecture: "Shizuoka", Range: "Independent", Region: "Chubu"},
	} {
		m := m
		if err := model.Create(ctx, &m); err != nil {
			t.Fatalf("create mountain: %v", err)
		}
	}

	queued := queuetest.New(client)
	client.Command("weather:refresh").AssertOK()
	queued.AssertPushed(jobs.RefreshRegionBatch{}, 2)
}

func TestRefreshRegionBatchPersistsAndPreservesPriorOnFailure(t *testing.T) {
	fake := &fakeOpenMeteoClient{}
	client := tests.New(t, laraveltest.WithServices(func(s *services.Services) {
		s.OpenMeteo = fake
	}))
	ctx := client.Context()

	m := models.Mountain{
		NameEN: "Odaigahara", NameJA: "大台ヶ原山", Reading: "おおだいがはらやま",
		ElevationM: 1695, Lat: 34.18, Lon: 136.10, Prefecture: "Nara", Range: "Kii", Region: "Kansai",
	}
	if err := model.Create(ctx, &m); err != nil {
		t.Fatalf("create mountain: %v", err)
	}

	fake.snaps = []models.ForecastSnapshot{
		{MountainID: m.ID, FetchedAt: time.Now().UTC(), TempC: 5.0, WindSpeedMS: 7.0, FreezingLevelM: 2200, WeatherCode: 1},
	}

	job := jobs.RefreshRegionBatch{Region: "Kansai"}
	if err := job.Handle(ctx); err != nil {
		t.Fatalf("first Handle: %v", err)
	}

	// Second run fails — prior snapshot must remain intact.
	fake.err = errors.New("open-meteo timeout")
	if err := job.Handle(ctx); err == nil {
		t.Fatal("expected error from failing Open-Meteo client")
	}

	var got []models.ForecastSnapshot
	got, err := model.Query[models.ForecastSnapshot]().Where("mountain_id", m.ID).Get(ctx)
	if err != nil {
		t.Fatalf("query snapshots: %v", err)
	}
	if len(got) != 1 || got[0].TempC != 5.0 {
		t.Fatalf("expected prior snapshot preserved, got %+v", got)
	}
	_ = openmeteo.ErrInvalidResponse
}
