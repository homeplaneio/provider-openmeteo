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

import "testing"

func TestCondition(t *testing.T) {
	cases := []struct {
		name  string
		code  int
		isDay bool
		want  string
	}{
		{"clear day", 0, true, ConditionSunny},
		{"clear night", 0, false, ConditionClearNight},
		{"mainly clear day", 1, true, ConditionPartlyCloudy},
		{"mainly clear night", 1, false, ConditionPartlyCloudy},
		{"partly cloudy", 2, true, ConditionPartlyCloudy},
		{"overcast", 3, true, ConditionCloudy},
		{"overcast night", 3, false, ConditionCloudy},
		{"fog", 45, true, ConditionFog},
		{"depositing rime fog", 48, false, ConditionFog},
		{"light drizzle", 51, true, ConditionRainy},
		{"drizzle", 53, true, ConditionRainy},
		{"dense drizzle", 55, true, ConditionRainy},
		{"freezing drizzle", 56, true, ConditionRainy},
		{"dense freezing drizzle", 57, true, ConditionRainy},
		{"slight rain", 61, true, ConditionRainy},
		{"rain", 63, false, ConditionRainy},
		{"heavy rain", 65, true, ConditionPouring},
		{"freezing rain", 66, true, ConditionSnowyRainy},
		{"heavy freezing rain", 67, false, ConditionSnowyRainy},
		{"slight snow", 71, true, ConditionSnowy},
		{"snow", 73, true, ConditionSnowy},
		{"heavy snow", 75, false, ConditionSnowy},
		{"snow grains", 77, true, ConditionSnowy},
		{"slight rain showers", 80, true, ConditionRainy},
		{"rain showers", 81, true, ConditionRainy},
		{"violent rain showers", 82, true, ConditionPouring},
		{"snow showers", 85, true, ConditionSnowy},
		{"heavy snow showers", 86, false, ConditionSnowy},
		{"thunderstorm", 95, true, ConditionLightning},
		{"thunderstorm with hail", 96, true, ConditionLightningRainy},
		{"thunderstorm with heavy hail", 99, false, ConditionLightningRainy},
		{"unknown code", 42, true, ConditionExceptional},
		{"unknown code night", 42, false, ConditionExceptional},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Condition(tc.code, tc.isDay); got != tc.want {
				t.Fatalf("Condition(%d, %v) = %q, want %q", tc.code, tc.isDay, got, tc.want)
			}
		})
	}
}
