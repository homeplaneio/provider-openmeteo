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

// Home Assistant weather conditions (the names the HA weather card
// renders).
const (
	ConditionSunny          = "sunny"
	ConditionClearNight     = "clear-night"
	ConditionPartlyCloudy   = "partlycloudy"
	ConditionCloudy         = "cloudy"
	ConditionFog            = "fog"
	ConditionRainy          = "rainy"
	ConditionPouring        = "pouring"
	ConditionSnowyRainy     = "snowy-rainy"
	ConditionSnowy          = "snowy"
	ConditionLightning      = "lightning"
	ConditionLightningRainy = "lightning-rainy"
	ConditionExceptional    = "exceptional"
)

// conditionByCode maps WMO weather interpretation codes to Home Assistant
// weather conditions. Clear sky is handled separately because it splits on
// day/night.
var conditionByCode = map[int]string{
	1: ConditionPartlyCloudy, 2: ConditionPartlyCloudy,
	3:  ConditionCloudy,
	45: ConditionFog, 48: ConditionFog,
	51: ConditionRainy, 53: ConditionRainy, 55: ConditionRainy, 56: ConditionRainy, 57: ConditionRainy,
	61: ConditionRainy, 63: ConditionRainy, 80: ConditionRainy, 81: ConditionRainy,
	65: ConditionPouring, 82: ConditionPouring,
	66: ConditionSnowyRainy, 67: ConditionSnowyRainy,
	71: ConditionSnowy, 73: ConditionSnowy, 75: ConditionSnowy, 77: ConditionSnowy, 85: ConditionSnowy, 86: ConditionSnowy,
	95: ConditionLightning,
	96: ConditionLightningRainy, 99: ConditionLightningRainy,
}

// Condition maps a WMO weather code (plus day/night) to a Home Assistant
// weather condition. Codes the map does not know come back
// ConditionExceptional — HA's catch-all for severe/unclassified weather.
func Condition(weatherCode int, isDay bool) string {
	if weatherCode == 0 {
		if isDay {
			return ConditionSunny
		}
		return ConditionClearNight
	}
	if c, ok := conditionByCode[weatherCode]; ok {
		return c
	}
	return ConditionExceptional
}
