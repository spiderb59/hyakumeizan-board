// Package scoring computes the transparent weekend hiking signal and season status.
package scoring

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"app/models"
)

// Badge represents the public weekend/season signal for a mountain.
type Badge string

const (
	// BadgeGood indicates favorable weekend conditions (score >= 70).
	BadgeGood Badge = "good"
	// BadgeMixed indicates marginal weekend conditions (score 40-69).
	BadgeMixed Badge = "mixed"
	// BadgePoor indicates unfavorable or unsafe weekend conditions (score < 40).
	BadgePoor Badge = "poor"
	// BadgeClosedWinter indicates the peak is closed for winter.
	BadgeClosedWinter Badge = "closed_winter"
	// BadgeRestricted indicates an active volcanic or park access restriction.
	BadgeRestricted Badge = "restricted"
)

// SeasonStatus represents the curated seasonal access state of a mountain.
type SeasonStatus string

const (
	// StatusInSeason indicates normal seasonal access.
	StatusInSeason SeasonStatus = "in_season"
	// StatusShoulder indicates early/late shoulder conditions near season boundaries.
	StatusShoulder SeasonStatus = "shoulder"
	// StatusClosedWinter indicates winter closure.
	StatusClosedWinter SeasonStatus = "closed_winter"
	// StatusRestricted indicates an active volcanic or official restriction.
	StatusRestricted SeasonStatus = "restricted"
)

// Result holds the computed weekend score, badge, season status, and human-readable reasons.
type Result struct {
	Score        int
	Badge        Badge
	SeasonStatus SeasonStatus
	Reasons      []string
}

type weekendHourly struct {
	Time                     []string  `json:"time"`
	ApparentTemperature      []float64 `json:"apparent_temperature"`
	WindSpeed10m             []float64 `json:"wind_speed_10m"`
	WindGusts10m             []float64 `json:"wind_gusts_10m"`
	Precipitation            []float64 `json:"precipitation"`
	PrecipitationProbability []int     `json:"precipitation_probability"`
	Visibility               []float64 `json:"visibility"`
	WeatherCode              []int     `json:"weather_code"`
	FreezingLevelHeight      []float64 `json:"freezing_level_height"`
}

// ResolveSeasonStatus evaluates a mountain's curated SeasonWindow at the given timestamp.
func ResolveSeasonStatus(w models.SeasonWindow, at time.Time) SeasonStatus {
	if w.Restricted {
		return StatusRestricted
	}
	jst := time.FixedZone("JST", 9*3600)
	local := at.In(jst)

	startDay, okStart := parseMonthDay(w.TypicalStart, local.Year())
	endDay, okEnd := parseMonthDay(w.TypicalEnd, local.Year())
	if !okStart || !okEnd {
		if w.WinterClosed {
			return StatusClosedWinter
		}
		return StatusInSeason
	}

	today := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, jst)
	inWindow := false
	nearShoulder := false
	if !endDay.Before(startDay) {
		inWindow = !today.Before(startDay) && !today.After(endDay)
		nearShoulder = (!today.Before(startDay.AddDate(0, 0, -14)) && today.Before(startDay)) ||
			(today.After(endDay) && !today.After(endDay.AddDate(0, 0, 14)))
	} else {
		// Year-wrapping season (e.g., Kyushu/lowland winter peaks).
		inWindow = !today.Before(startDay) || !today.After(endDay)
	}

	if inWindow {
		return StatusInSeason
	}
	if nearShoulder {
		return StatusShoulder
	}
	if w.WinterClosed {
		return StatusClosedWinter
	}
	return StatusShoulder
}

// EvaluateWeekend scores upcoming Saturday-Sunday daylight conditions from a ForecastSnapshot.
func EvaluateWeekend(snap models.ForecastSnapshot, m models.Mountain, w models.SeasonWindow, at time.Time) Result {
	cond := extractWeekendWorst(snap)
	score := 100
	reasons := make([]string, 0, 5)

	if cond.wind >= 20 {
		score -= 40
		reasons = append(reasons, fmt.Sprintf("dangerous summit wind %.0f m/s", cond.wind))
	} else if cond.wind >= 15 {
		score -= 25
		reasons = append(reasons, fmt.Sprintf("strong wind %.0f m/s", cond.wind))
	} else if cond.wind >= 10 {
		score -= 12
		reasons = append(reasons, fmt.Sprintf("breezy %.0f m/s", cond.wind))
	}

	if cond.gust >= 28 {
		score -= 20
		reasons = append(reasons, fmt.Sprintf("severe gusts %.0f m/s", cond.gust))
	} else if cond.gust >= 20 {
		score -= 10
	}

	if cond.precip >= 5.0 {
		score -= 25
		reasons = append(reasons, fmt.Sprintf("heavy precip %.1f mm", cond.precip))
	} else if cond.precip >= 1.0 {
		score -= 12
		reasons = append(reasons, fmt.Sprintf("rain %.1f mm", cond.precip))
	}

	if cond.precipProb >= 60 {
		score -= 10
		reasons = append(reasons, fmt.Sprintf("precip chance %d%%", cond.precipProb))
	}

	if cond.vis > 0 && cond.vis < 2000 {
		score -= 15
		reasons = append(reasons, fmt.Sprintf("low visibility %dm", cond.vis))
	} else if cond.vis > 0 && cond.vis < 6000 {
		score -= 8
	}

	if cond.freezing > 0 && m.ElevationM-cond.freezing >= 300 && (cond.precip > 0.2 || cond.precipProb >= 50) {
		score -= 35
		reasons = append(reasons, fmt.Sprintf("ice risk: freezing level %dm < summit %dm", cond.freezing, m.ElevationM))
	}

	if cond.appTemp <= -15 || cond.appTemp >= 32 {
		score -= 20
		reasons = append(reasons, fmt.Sprintf("extreme apparent temp %.0f°C", cond.appTemp))
	}

	if isThunderstorm(cond.wcode) {
		if score > 25 {
			score = 25
		}
		reasons = append(reasons, "thunderstorm risk")
	}

	if cond.wind >= 20 && score > 25 {
		score = 25
	}

	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}

	badge := BadgePoor
	switch {
	case score >= 70:
		badge = BadgeGood
	case score >= 40:
		badge = BadgeMixed
	}

	status := ResolveSeasonStatus(w, at)
	switch status {
	case StatusRestricted:
		badge = BadgeRestricted
		note := "access restricted"
		if w.RestrictionNote != "" {
			note = w.RestrictionNote
		}
		reasons = append([]string{note}, reasons...)
	case StatusClosedWinter:
		badge = BadgeClosedWinter
		reasons = append([]string{"closed for winter season"}, reasons...)
	}

	return Result{
		Score:        score,
		Badge:        badge,
		SeasonStatus: status,
		Reasons:      reasons,
	}
}

type conditions struct {
	appTemp    float64
	wind       float64
	gust       float64
	precip     float64
	precipProb int
	vis        int
	freezing   int
	wcode      int
}

func extractWeekendWorst(snap models.ForecastSnapshot) conditions {
	c := conditions{
		appTemp:    snap.ApparentTempC,
		wind:       snap.WindSpeedMS,
		gust:       snap.WindGustMS,
		precip:     snap.PrecipMM,
		precipProb: snap.PrecipProbPct,
		vis:        snap.VisibilityM,
		freezing:   snap.FreezingLevelM,
		wcode:      snap.WeatherCode,
	}
	if snap.WeekendPayloadJSON == "" {
		return c
	}

	var h weekendHourly
	if err := json.Unmarshal([]byte(snap.WeekendPayloadJSON), &h); err != nil || len(h.Time) == 0 {
		return c
	}

	matched := 0
	for i, ts := range h.Time {
		t, err := time.Parse("2006-01-02T15:04", ts)
		if err != nil {
			continue
		}
		wd := t.Weekday()
		if (wd != time.Saturday && wd != time.Sunday) || t.Hour() < 6 || t.Hour() > 17 {
			continue
		}
		matched++
		if i < len(h.WindSpeed10m) && h.WindSpeed10m[i] > c.wind {
			c.wind = h.WindSpeed10m[i]
		}
		if i < len(h.WindGusts10m) && h.WindGusts10m[i] > c.gust {
			c.gust = h.WindGusts10m[i]
		}
		if i < len(h.Precipitation) && h.Precipitation[i] > c.precip {
			c.precip = h.Precipitation[i]
		}
		if i < len(h.PrecipitationProbability) && h.PrecipitationProbability[i] > c.precipProb {
			c.precipProb = h.PrecipitationProbability[i]
		}
		if i < len(h.Visibility) && h.Visibility[i] > 0 && (c.vis == 0 || int(h.Visibility[i]) < c.vis) {
			c.vis = int(h.Visibility[i])
		}
		if i < len(h.FreezingLevelHeight) && h.FreezingLevelHeight[i] > 0 && (c.freezing == 0 || int(h.FreezingLevelHeight[i]) < c.freezing) {
			c.freezing = int(h.FreezingLevelHeight[i])
		}
		if i < len(h.ApparentTemperature) && h.ApparentTemperature[i] < c.appTemp {
			c.appTemp = h.ApparentTemperature[i]
		}
		if i < len(h.WeatherCode) && isThunderstorm(h.WeatherCode[i]) {
			c.wcode = h.WeatherCode[i]
		}
	}
	_ = matched
	return c
}

func isThunderstorm(code int) bool {
	return code == 95 || code == 96 || code == 99
}

func parseMonthDay(mmdd string, year int) (time.Time, bool) {
	parts := strings.Split(mmdd, "-")
	if len(parts) != 2 {
		return time.Time{}, false
	}
	m, err1 := strconv.Atoi(parts[0])
	d, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || m < 1 || m > 12 || d < 1 || d > 31 {
		return time.Time{}, false
	}
	jst := time.FixedZone("JST", 9*3600)
	return time.Date(year, time.Month(m), d, 0, 0, 0, 0, jst), true
}
