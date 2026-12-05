// Package board builds and caches the Hyaku-meizan Board payload.
package board

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/model"
	"go.laravel.com/tracing"

	"app/models"
	"app/services/scoring"
)

const cacheKey = "board:payload:v1"
const staleAfter = 3 * time.Hour

// Payload is the cached response shared by the Inertia board and GET /api/mountains.
type Payload struct {
	UpdatedAt      string        `json:"updated_at"`
	Stale          bool          `json:"stale"`
	QuestCompleted int           `json:"quest_completed"`
	Mountains      []MountainDTO `json:"mountains"`
}

// MountainDTO represents one mountain row with snapshot, weekend score, and season status.
type MountainDTO struct {
	ID             int64            `json:"id"`
	NameEN         string           `json:"name_en"`
	NameJA         string           `json:"name_ja"`
	Reading        string           `json:"reading"`
	ElevationM     int              `json:"elevation_m"`
	Lat            float64          `json:"lat"`
	Lon            float64          `json:"lon"`
	Prefecture     string           `json:"prefecture"`
	Range          string           `json:"range"`
	Region         string           `json:"region"`
	SeasonStatus   string           `json:"season_status"`
	SeasonWindow   *SeasonWindowDTO `json:"season_window,omitempty"`
	LatestSnapshot *SnapshotDTO     `json:"latest_snapshot,omitempty"`
	WeekendScore   *ScoreDTO        `json:"weekend_score,omitempty"`
	Climb          *ClimbDTO        `json:"climb,omitempty"`
}

// ClimbDTO exposes a completed quest entry for a mountain.
type ClimbDTO struct {
	ClimbedAt    string `json:"climbed_at"`
	SpotGuideURL string `json:"spot_guide_url,omitempty"`
	VideoURL     string `json:"video_url,omitempty"`
	Notes        string `json:"notes,omitempty"`
}

// SeasonWindowDTO exposes curated season metadata.
type SeasonWindowDTO struct {
	TypicalStart    string `json:"typical_start"`
	TypicalEnd      string `json:"typical_end"`
	WinterClosed    bool   `json:"winter_closed"`
	Restricted      bool   `json:"restricted"`
	RestrictionNote string `json:"restriction_note,omitempty"`
	OfficialURL     string `json:"official_url"`
}

// SnapshotDTO exposes the latest summit weather metrics (omitting raw weekend hourly JSON).
type SnapshotDTO struct {
	FetchedAt      string  `json:"fetched_at"`
	TempC          float64 `json:"temp_c"`
	ApparentTempC  float64 `json:"apparent_temp_c"`
	WindSpeedMS    float64 `json:"wind_speed_ms"`
	WindGustMS     float64 `json:"wind_gust_ms"`
	PrecipMM       float64 `json:"precip_mm"`
	SnowDepthCM    float64 `json:"snow_depth_cm"`
	FreezingLevelM int     `json:"freezing_level_m"`
	WeatherCode    int     `json:"weather_code"`
}

// ScoreDTO exposes the computed weekend signal and transparent reasons.
type ScoreDTO struct {
	Score   int      `json:"score"`
	Badge   string   `json:"badge"`
	Reasons []string `json:"reasons"`
}

// LoadPayload returns the cached 100-mountain board payload, building and caching it on miss.
func LoadPayload(ctx context.Context) (Payload, error) {
	ctx, span := tracing.Start(ctx, "board.LoadPayload")
	defer span.End()

	if cached, ok, err := cache.Get[Payload](ctx, cacheKey); err == nil && ok {
		return cached, nil
	}

	mountains, err := model.Query[models.Mountain]().
		With("latest_snapshot", "season_window", "weekend_score", "climb").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return Payload{}, fmt.Errorf("load board mountains: %w", err)
	}

	now := time.Now().UTC()
	var latestFetch time.Time
	questCompleted := 0
	dtos := make([]MountainDTO, len(mountains))
	for i, m := range mountains {
		dtos[i] = toDTO(m, now, false)
		if m.LatestSnapshot != nil && m.LatestSnapshot.FetchedAt.After(latestFetch) {
			latestFetch = m.LatestSnapshot.FetchedAt
		}
		if m.Climb != nil {
			questCompleted++
		}
	}

	stale := latestFetch.IsZero() || now.Sub(latestFetch) > staleAfter
	updatedAt := now.Format(time.RFC3339)
	if !latestFetch.IsZero() {
		updatedAt = latestFetch.UTC().Format(time.RFC3339)
	}

	payload := Payload{
		UpdatedAt:      updatedAt,
		Stale:          stale,
		QuestCompleted: questCompleted,
		Mountains:      dtos,
	}

	_ = cache.Put(ctx, cacheKey, payload, staleAfter)
	return payload, nil
}

// LoadMountainDetail loads a single mountain with full season window, snapshot, and score.
func LoadMountainDetail(ctx context.Context, id int64) (MountainDTO, error) {
	ctx, span := tracing.Start(ctx, "board.LoadMountainDetail", "mountain.id", id)
	defer span.End()

	m, err := model.Query[models.Mountain]().
		With("latest_snapshot", "season_window", "weekend_score", "climb").
		Where("id", "=", id).
		First(ctx)
	if err != nil {
		return MountainDTO{}, err
	}
	return toDTO(m, time.Now().UTC(), true), nil
}

// InvalidateCache removes the cached board payload so the next read rebuilds it.
func InvalidateCache(ctx context.Context) error {
	return cache.Forget(ctx, cacheKey)
}

func toDTO(m models.Mountain, now time.Time, includeSeasonWindow bool) MountainDTO {
	var window models.SeasonWindow
	if m.SeasonWindow != nil {
		window = *m.SeasonWindow
	}
	status := scoring.ResolveSeasonStatus(window, now)

	dto := MountainDTO{
		ID:           m.ID,
		NameEN:       m.NameEN,
		NameJA:       m.NameJA,
		Reading:      m.Reading,
		ElevationM:   m.ElevationM,
		Lat:          m.Lat,
		Lon:          m.Lon,
		Prefecture:   m.Prefecture,
		Range:        m.Range,
		Region:       m.Region,
		SeasonStatus: string(status),
	}

	if includeSeasonWindow && m.SeasonWindow != nil {
		dto.SeasonWindow = &SeasonWindowDTO{
			TypicalStart:    m.SeasonWindow.TypicalStart,
			TypicalEnd:      m.SeasonWindow.TypicalEnd,
			WinterClosed:    m.SeasonWindow.WinterClosed,
			Restricted:      m.SeasonWindow.Restricted,
			RestrictionNote: m.SeasonWindow.RestrictionNote,
			OfficialURL:     m.SeasonWindow.OfficialURL,
		}
	}

	if m.LatestSnapshot != nil {
		s := m.LatestSnapshot
		dto.LatestSnapshot = &SnapshotDTO{
			FetchedAt:      s.FetchedAt.UTC().Format(time.RFC3339),
			TempC:          s.TempC,
			ApparentTempC:  s.ApparentTempC,
			WindSpeedMS:    s.WindSpeedMS,
			WindGustMS:     s.WindGustMS,
			PrecipMM:       s.PrecipMM,
			SnowDepthCM:    s.SnowDepthCM,
			FreezingLevelM: s.FreezingLevelM,
			WeatherCode:    s.WeatherCode,
		}
	}

	if m.WeekendScore != nil {
		var reasons []string
		_ = json.Unmarshal([]byte(m.WeekendScore.ReasonsJSON), &reasons)
		if reasons == nil {
			reasons = []string{}
		}
		dto.WeekendScore = &ScoreDTO{
			Score:   m.WeekendScore.Score,
			Badge:   m.WeekendScore.Badge,
			Reasons: reasons,
		}
	}

	if m.Climb != nil {
		dto.Climb = &ClimbDTO{
			ClimbedAt:    m.Climb.ClimbedAt.UTC().Format("2006-01-02"),
			SpotGuideURL: m.Climb.SpotGuideURL,
			VideoURL:     m.Climb.VideoURL,
			Notes:        m.Climb.Notes,
		}
	}

	return dto
}
