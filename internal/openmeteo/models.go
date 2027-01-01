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

package openmeteo

// A ForecastResponse is the subset of the Open-Meteo /v1/forecast reply the
// provider requests: the current conditions plus the daily forecast, in the
// API's default units (°C, km/h, hPa, mm).
type ForecastResponse struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timezone  string  `json:"timezone"`
	Current   Current `json:"current"`
	Daily     Daily   `json:"daily"`
}

// Current is the current-weather block (the `current=` query selection).
type Current struct {
	// Time is the model timestamp of the reading (location-local).
	Time string `json:"time"`
	// Temperature is the air temperature at 2 m in °C.
	Temperature float64 `json:"temperature_2m"`
	// Humidity is the relative humidity at 2 m in percent.
	Humidity int `json:"relative_humidity_2m"`
	// IsDay is 1 during daylight, 0 at night.
	IsDay int `json:"is_day"`
	// WeatherCode is the WMO weather interpretation code.
	WeatherCode int `json:"weather_code"`
	// WindSpeed is the wind speed at 10 m in km/h.
	WindSpeed float64 `json:"wind_speed_10m"`
	// WindDirection is the wind direction at 10 m in degrees.
	WindDirection int `json:"wind_direction_10m"`
	// SurfacePressure is the surface air pressure in hPa.
	SurfacePressure float64 `json:"surface_pressure"`
}

// Daily is the daily-forecast block (the `daily=` query selection): parallel
// arrays, one entry per day starting today.
type Daily struct {
	Time                        []string  `json:"time"`
	WeatherCode                 []int     `json:"weather_code"`
	TemperatureMax              []float64 `json:"temperature_2m_max"`
	TemperatureMin              []float64 `json:"temperature_2m_min"`
	PrecipitationSum            []float64 `json:"precipitation_sum"`
	PrecipitationProbabilityMax []int     `json:"precipitation_probability_max"`
	WindSpeedMax                []float64 `json:"wind_speed_10m_max"`
}

// apiError is the Open-Meteo error reply ({"error":true,"reason":"..."}).
type apiError struct {
	Error  bool   `json:"error"`
	Reason string `json:"reason"`
}
