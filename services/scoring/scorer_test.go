package scoring_test

import (
	"testing"
	"time"

	"app/models"
	"app/services/scoring"
)

func TestEvaluateWeekend(t *testing.T) {
	summer := time.Date(2026, 8, 7, 12, 0, 0, 0, time.FixedZone("JST", 9*3600))
	winter := time.Date(2026, 1, 15, 12, 0, 0, 0, time.FixedZone("JST", 9*3600))

	openWindow := models.SeasonWindow{
		TypicalStart: "06-01",
		TypicalEnd:   "10-31",
		WinterClosed: true,
	}
	restrictedWindow := models.SeasonWindow{
		TypicalStart:    "05-01",
		TypicalEnd:      "11-15",
		Restricted:      true,
		RestrictionNote: "JMA volcanic alert level 2",
	}

	peak := models.Mountain{ID: 1, NameEN: "Test Peak", ElevationM: 2500}

	tests := []struct {
		name      string
		snap      models.ForecastSnapshot
		window    models.SeasonWindow
		at        time.Time
		wantBadge scoring.Badge
		minScore  int
		maxScore  int
	}{
		{
			name: "calm clear summer weekend scores Good",
			snap: models.ForecastSnapshot{
				TempC: 14, ApparentTempC: 13, WindSpeedMS: 4, WindGustMS: 7,
				PrecipMM: 0, PrecipProbPct: 10, VisibilityM: 24000, FreezingLevelM: 4200, WeatherCode: 1,
			},
			window:    openWindow,
			at:        summer,
			wantBadge: scoring.BadgeGood,
			minScore:  70,
			maxScore:  100,
		},
		{
			name: "moderate wind and rain scores Mixed",
			snap: models.ForecastSnapshot{
				TempC: 8, ApparentTempC: 4, WindSpeedMS: 13, WindGustMS: 17,
				PrecipMM: 2.5, PrecipProbPct: 60, VisibilityM: 5000, FreezingLevelM: 3200, WeatherCode: 61,
			},
			window:    openWindow,
			at:        summer,
			wantBadge: scoring.BadgeMixed,
			minScore:  40,
			maxScore:  69,
		},
		{
			name: "hard veto on wind >= 20 m/s forces Poor",
			snap: models.ForecastSnapshot{
				TempC: 12, ApparentTempC: 8, WindSpeedMS: 21, WindGustMS: 28,
				PrecipMM: 0, PrecipProbPct: 0, VisibilityM: 20000, FreezingLevelM: 4000, WeatherCode: 1,
			},
			window:    openWindow,
			at:        summer,
			wantBadge: scoring.BadgePoor,
			minScore:  0,
			maxScore:  39,
		},
		{
			name: "hard veto on thunderstorm code forces Poor",
			snap: models.ForecastSnapshot{
				TempC: 15, ApparentTempC: 14, WindSpeedMS: 5, WindGustMS: 9,
				PrecipMM: 4, PrecipProbPct: 80, VisibilityM: 8000, FreezingLevelM: 4000, WeatherCode: 95,
			},
			window:    openWindow,
			at:        summer,
			wantBadge: scoring.BadgePoor,
			minScore:  0,
			maxScore:  39,
		},
		{
			name: "ice risk when freezing level far below summit with precip",
			snap: models.ForecastSnapshot{
				TempC: -2, ApparentTempC: -9, WindSpeedMS: 12, WindGustMS: 16,
				PrecipMM: 2.0, PrecipProbPct: 70, VisibilityM: 3000, FreezingLevelM: 1800, WeatherCode: 71,
			},
			window:    openWindow,
			at:        summer,
			wantBadge: scoring.BadgePoor,
			minScore:  0,
			maxScore:  39,
		},
		{
			name: "winter closure overrides good forecast",
			snap: models.ForecastSnapshot{
				TempC: 5, ApparentTempC: 3, WindSpeedMS: 3, WindGustMS: 5,
				PrecipMM: 0, PrecipProbPct: 0, VisibilityM: 24000, FreezingLevelM: 3000, WeatherCode: 0,
			},
			window:    openWindow,
			at:        winter,
			wantBadge: scoring.BadgeClosedWinter,
			minScore:  0,
			maxScore:  100,
		},
		{
			name: "volcanic restriction overrides good forecast",
			snap: models.ForecastSnapshot{
				TempC: 15, ApparentTempC: 15, WindSpeedMS: 3, WindGustMS: 5,
				PrecipMM: 0, PrecipProbPct: 0, VisibilityM: 24000, FreezingLevelM: 4000, WeatherCode: 0,
			},
			window:    restrictedWindow,
			at:        summer,
			wantBadge: scoring.BadgeRestricted,
			minScore:  0,
			maxScore:  100,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := scoring.EvaluateWeekend(tc.snap, peak, tc.window, tc.at)
			if res.Badge != tc.wantBadge {
				t.Errorf("want badge %q, got %q (score=%d reasons=%v)", tc.wantBadge, res.Badge, res.Score, res.Reasons)
			}
			if res.Score < tc.minScore || res.Score > tc.maxScore {
				t.Errorf("score %d outside [%d, %d]", res.Score, tc.minScore, tc.maxScore)
			}
		})
	}
}

func FuzzEvaluateWeekend(f *testing.F) {
	f.Add(10.0, 8.0, 5.0, 8.0, 0.0, 10, 20000, 3000, 1, 2000, `{"time":["2026-08-08T12:00"],"temperature_2m":[10]}`)
	f.Add(-20.0, -32.0, 25.0, 35.0, 12.0, 95, 200, 900, 95, 3776, `{bad json`)

	now := time.Date(2026, 8, 7, 12, 0, 0, 0, time.UTC)
	window := models.SeasonWindow{TypicalStart: "06-01", TypicalEnd: "10-31", WinterClosed: true}

	f.Fuzz(func(t *testing.T, temp, appTemp, wind, gust, precip float64, prob, vis, fl, wcode, elev int, payload string) {
		snap := models.ForecastSnapshot{
			TempC: temp, ApparentTempC: appTemp, WindSpeedMS: wind, WindGustMS: gust,
			PrecipMM: precip, PrecipProbPct: prob, VisibilityM: vis, FreezingLevelM: fl,
			WeatherCode: wcode, WeekendPayloadJSON: payload,
		}
		m := models.Mountain{ID: 1, ElevationM: elev}
		res := scoring.EvaluateWeekend(snap, m, window, now)
		if res.Score < 0 || res.Score > 100 {
			t.Fatalf("score out of [0,100]: %d", res.Score)
		}
	})
}
