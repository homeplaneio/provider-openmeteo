/*
Copyright 2026 The Homeplane Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// Package openmeteo is a minimal client for the free Open-Meteo forecast
// API (https://open-meteo.com). No API key, no account: one GET per poll
// returns the current conditions and the daily forecast for a coordinate.
// The provider keeps the API's default units — °C, km/h, hPa, mm — which
// are exactly the homeplane weather contract units.
package openmeteo

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const (
	// defaultBaseURL is the public, key-less forecast endpoint.
	defaultBaseURL = "https://api.open-meteo.com/v1/forecast"

	// currentSelection and dailySelection are the fixed variable sets the
	// provider requests — everything the weather contract exposes, nothing
	// more.
	currentSelection = "temperature_2m,relative_humidity_2m,is_day,weather_code,wind_speed_10m,wind_direction_10m,surface_pressure"
	dailySelection   = "weather_code,temperature_2m_max,temperature_2m_min,precipitation_sum,precipitation_probability_max,wind_speed_10m_max"
)

// Client fetches forecasts from the Open-Meteo API. It is stateless and
// safe for concurrent use.
type Client struct {
	http    *http.Client
	baseURL string
}

// Option configures a Client.
type Option func(*Client)

// WithHTTPClient overrides the default HTTP client (timeouts, transport).
func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) { c.http = h }
}

// WithBaseURL overrides the forecast endpoint (tests).
func WithBaseURL(u string) Option {
	return func(c *Client) { c.baseURL = u }
}

// NewClient returns a Client for the public Open-Meteo API.
func NewClient(opts ...Option) *Client {
	c := &Client{
		http:    &http.Client{Timeout: 10 * time.Second},
		baseURL: defaultBaseURL,
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// Forecast fetches the current conditions and the daily forecast for one
// coordinate. forecastDays is how many daily entries to request (today
// included, max 16 upstream).
func (c *Client) Forecast(ctx context.Context, latitude, longitude float64, forecastDays int) (*ForecastResponse, error) {
	q := url.Values{
		"latitude":      {strconv.FormatFloat(latitude, 'f', -1, 64)},
		"longitude":     {strconv.FormatFloat(longitude, 'f', -1, 64)},
		"timezone":      {"auto"},
		"forecast_days": {strconv.Itoa(forecastDays)},
		"current":       {currentSelection},
		"daily":         {dailySelection},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"?"+q.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("cannot build Open-Meteo request: %w", err)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cannot reach the Open-Meteo API: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck // nothing to do about a close error on a read
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("cannot read Open-Meteo response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		apiErr := apiError{}
		if json.Unmarshal(body, &apiErr) == nil && apiErr.Reason != "" {
			return nil, fmt.Errorf("Open-Meteo returned %d: %s", resp.StatusCode, apiErr.Reason)
		}
		return nil, fmt.Errorf("Open-Meteo returned %d", resp.StatusCode)
	}
	out := &ForecastResponse{}
	if err := json.Unmarshal(body, out); err != nil {
		return nil, fmt.Errorf("cannot decode Open-Meteo forecast: %w", err)
	}
	return out, nil
}
