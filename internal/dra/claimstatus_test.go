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

package dra

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/homeplaneio/homeplane-runtime/contract"

	"github.com/homeplane-io/provider-openmeteo/internal/openmeteo"
)

func sampleSnapshot() openmeteo.Snapshot {
	return openmeteo.Snapshot{
		ID:   "49.85,8.63",
		Name: "home",
		Current: openmeteo.Current{
			Time:            "2026-12-18T12:00",
			Temperature:     11.4,
			Humidity:        82,
			IsDay:           1,
			WeatherCode:     61,
			WindSpeed:       14.8,
			WindDirection:   230,
			SurfacePressure: 1007.2,
		},
		Days: []openmeteo.Day{
			{
				Time: "2026-12-18", WeatherCode: 61,
				TemperatureMax: 12.3, TemperatureMin: 6.1,
				PrecipitationSum: 4.2, PrecipitationProbability: 85,
				WindSpeedMax: 22.7,
			},
			{
				Time: "2026-12-19", WeatherCode: 3,
				TemperatureMax: 9, TemperatureMin: 3.5,
				PrecipitationSum: 0, PrecipitationProbability: 20,
				WindSpeedMax: 18,
			},
		},
		FetchedAt: time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC),
	}
}

// goldenPayload is the flat vendor-neutral contract payload for the sample
// snapshot, exactly as it is written into the claim status data.
const goldenPayload = `{` +
	`"address":"49.85,8.63",` +
	`"condition":"rainy",` +
	`"forecastDaily":[` +
	`{"condition":"rainy","precipitation":4.2,"precipitationProbability":85,"temperature":12.3,"templow":6.1,"time":"2026-12-18","windSpeed":22.7},` +
	`{"condition":"cloudy","precipitation":0,"precipitationProbability":20,"temperature":9,"templow":3.5,"time":"2026-12-19","windSpeed":18}` +
	`],` +
	`"humidity":82,` +
	`"kind":"weather",` +
	`"pressure":1007.2,` +
	`"temperature":11.4,` +
	`"windBearing":230,` +
	`"windSpeed":14.8` +
	`}`

func TestWeatherDataGolden(t *testing.T) {
	snap := sampleSnapshot()
	raw, err := json.Marshal(weatherData("weather", snap.ID, snap))
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(raw) != goldenPayload {
		t.Fatalf("payload mismatch\n got: %s\nwant: %s", raw, goldenPayload)
	}
}

func TestWeatherDataNightCondition(t *testing.T) {
	snap := sampleSnapshot()
	snap.Current.WeatherCode = 0
	snap.Current.IsDay = 0
	data := weatherData("weather", snap.ID, snap)
	if data["condition"] != "clear-night" {
		t.Fatalf("condition = %v, want clear-night", data["condition"])
	}
}

func TestCarryAllKeepsPreviousWeather(t *testing.T) {
	// A transient unreachable with no in-memory snapshot (provider
	// restart): the claim's previous data is carried forward.
	prev := contract.Data{}
	if err := json.Unmarshal([]byte(goldenPayload), &prev); err != nil {
		t.Fatalf("Unmarshal golden: %v", err)
	}
	payload := contract.Data{keyKind: "weather", keyAddress: "49.85,8.63"}
	payload.CarryAll(prev)
	if payload["condition"] != "rainy" {
		t.Fatalf("condition = %v, want carried rainy", payload["condition"])
	}
	if payload["temperature"] != 11.4 {
		t.Fatalf("temperature = %v, want carried 11.4", payload["temperature"])
	}
	if _, ok := payload["forecastDaily"]; !ok {
		t.Fatal("forecastDaily not carried forward")
	}
}
