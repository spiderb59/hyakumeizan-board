// Package openmeteo fetches and normalises summit weather forecasts from Open-Meteo.
package openmeteo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"app/models"
)

// DefaultBaseURL is the Open-Meteo forecast endpoint.
const DefaultBaseURL = "https://api.open-meteo.com/v1/forecast"

const hourlyVariables = "temperature_2m,apparent_temperature,wind_speed_10m,wind_gusts_10m,wind_speed_700hPa,precipitation,precipitation_probability,snowfall,snow_depth,cloud_cover,visibility,weather_code,freezing_level_height"

// ErrInvalidResponse indicates malformed or mismatched Open-Meteo JSON.
var ErrInvalidResponse = errors.New("invalid open-meteo response")

// Client fetches batched summit weather snapshots for mountains.
type Client interface {
	FetchBatch(ctx context.Context, mountains []models.Mountain) ([]models.ForecastSnapshot, error)
}

// HTTPClient calls the Open-Meteo forecast API over HTTP.
type HTTPClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewHTTPClient constructs an HTTPClient with a default 15s timeout when hc is nil.
func NewHTTPClient(baseURL string, hc *http.Client) *HTTPClient {
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	if hc == nil {
		hc = &http.Client{Timeout: 15 * time.Second}
	}
	return &HTTPClient{baseURL: baseURL, httpClient: hc}
}

// FetchBatch requests jma_seamless forecasts for all mountains in one batched call.
func (c *HTTPClient) FetchBatch(ctx context.Context, mountains []models.Mountain) ([]models.ForecastSnapshot, error) {
	if len(mountains) == 0 {
		return nil, nil
	}

	lats := make([]string, len(mountains))
	lons := make([]string, len(mountains))
	elevs := make([]string, len(mountains))
	for i, m := range mountains {
		lats[i] = strconv.FormatFloat(m.Lat, 'f', 4, 64)
		lons[i] = strconv.FormatFloat(m.Lon, 'f', 4, 64)
		elevs[i] = strconv.Itoa(m.ElevationM)
	}

	params := url.Values{}
	params.Set("latitude", strings.Join(lats, ","))
	params.Set("longitude", strings.Join(lons, ","))
	params.Set("elevation", strings.Join(elevs, ","))
	params.Set("models", "jma_seamless")
	params.Set("hourly", hourlyVariables)
	params.Set("timezone", "Asia/Tokyo")

	endpoint := c.baseURL + "?" + params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("build open-meteo request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request open-meteo: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("read open-meteo body: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("open-meteo status %d: %w", resp.StatusCode, ErrInvalidResponse)
	}

	return ParseResponse(body, mountains, time.Now().UTC())
}

type locationPayload struct {
	Hourly hourlyPayload `json:"hourly"`
}

type hourlyPayload struct {
	Time                     []string  `json:"time"`
	Temperature2m            []float64 `json:"temperature_2m"`
	ApparentTemperature      []float64 `json:"apparent_temperature"`
	WindSpeed10m             []float64 `json:"wind_speed_10m"`
	WindGusts10m             []float64 `json:"wind_gusts_10m"`
	WindSpeed700hPa          []float64 `json:"wind_speed_700hPa"`
	Precipitation            []float64 `json:"precipitation"`
	PrecipitationProbability []int     `json:"precipitation_probability"`
	Snowfall                 []float64 `json:"snowfall"`
	SnowDepth                []float64 `json:"snow_depth"`
	CloudCover               []int     `json:"cloud_cover"`
	Visibility               []float64 `json:"visibility"`
	WeatherCode              []int     `json:"weather_code"`
	FreezingLevelHeight      []float64 `json:"freezing_level_height"`
}

// ParseResponse normalises a single or batched Open-Meteo JSON response into ForecastSnapshots.
func ParseResponse(raw []byte, mountains []models.Mountain, fetchedAt time.Time) ([]models.ForecastSnapshot, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil, ErrInvalidResponse
	}

	var locations []locationPayload
	if trimmed[0] == '[' {
		if err := json.Unmarshal(trimmed, &locations); err != nil {
			return nil, fmt.Errorf("decode open-meteo array: %w", ErrInvalidResponse)
		}
	} else {
		var single locationPayload
		if err := json.Unmarshal(trimmed, &single); err != nil {
			return nil, fmt.Errorf("decode open-meteo object: %w", ErrInvalidResponse)
		}
		locations = []locationPayload{single}
	}

	if len(locations) == 0 || len(locations) != len(mountains) {
		return nil, fmt.Errorf("location count %d != mountains %d: %w", len(locations), len(mountains), ErrInvalidResponse)
	}

	snapshots := make([]models.ForecastSnapshot, len(mountains))
	for i, loc := range locations {
		if len(loc.Hourly.Time) == 0 {
			return nil, fmt.Errorf("empty hourly time series at index %d: %w", i, ErrInvalidResponse)
		}
		hourlyJSON, err := json.Marshal(loc.Hourly)
		if err != nil {
			return nil, fmt.Errorf("marshal hourly payload: %w", err)
		}

		snapshots[i] = models.ForecastSnapshot{
			MountainID:         mountains[i].ID,
			FetchedAt:          fetchedAt.UTC(),
			TempC:              atFloat(loc.Hourly.Temperature2m, 0),
			ApparentTempC:      atFloat(loc.Hourly.ApparentTemperature, 0),
			WindSpeedMS:        atFloat(loc.Hourly.WindSpeed10m, 0),
			WindGustMS:         atFloat(loc.Hourly.WindGusts10m, 0),
			Wind700hPaMS:       atFloat(loc.Hourly.WindSpeed700hPa, 0),
			PrecipMM:           atFloat(loc.Hourly.Precipitation, 0),
			PrecipProbPct:      atInt(loc.Hourly.PrecipitationProbability, 0),
			SnowfallCM:         atFloat(loc.Hourly.Snowfall, 0),
			SnowDepthCM:        atFloat(loc.Hourly.SnowDepth, 0) * 100.0,
			CloudCoverPct:      atInt(loc.Hourly.CloudCover, 0),
			VisibilityM:        int(atFloat(loc.Hourly.Visibility, 0)),
			FreezingLevelM:     int(atFloat(loc.Hourly.FreezingLevelHeight, 0)),
			WeatherCode:        atInt(loc.Hourly.WeatherCode, 0),
			WeekendPayloadJSON: string(hourlyJSON),
		}
	}

	return snapshots, nil
}

func atFloat(s []float64, idx int) float64 {
	if idx < 0 || idx >= len(s) {
		return 0
	}
	return s[idx]
}

func atInt(s []int, idx int) int {
	if idx < 0 || idx >= len(s) {
		return 0
	}
	return s[idx]
}
