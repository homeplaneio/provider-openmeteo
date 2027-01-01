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

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
)

// WeatherParameters are the configurable fields of a Weather. The weather
// is observe-only — there is nothing to configure; the struct exists for
// the managed-resource shape. The device address ("<lat>,<lon>") lives in
// the crossplane.io/external-name annotation.
type WeatherParameters struct{}

// A ForecastDay is one daily forecast entry.
type ForecastDay struct {
	// Time is the forecast day (YYYY-MM-DD, location-local).
	Time string `json:"time"`

	// Condition is the Home Assistant weather condition for the day
	// (derived from the WMO weather code, daytime variant).
	Condition string `json:"condition"`

	// Temperature is the daily maximum temperature in °C.
	Temperature float64 `json:"temperature"`

	// TempLow is the daily minimum temperature in °C.
	TempLow float64 `json:"templow"`

	// Precipitation is the daily precipitation sum in mm.
	Precipitation float64 `json:"precipitation"`

	// PrecipitationProbability is the daily maximum precipitation
	// probability in percent.
	PrecipitationProbability int `json:"precipitationProbability"`

	// WindSpeed is the daily maximum wind speed in km/h.
	WindSpeed float64 `json:"windSpeed"`
}

// WeatherObservation are the observable fields of a Weather: the current
// conditions plus the daily forecast, as last fetched from Open-Meteo.
type WeatherObservation struct {
	// Condition is the current Home Assistant weather condition (derived
	// from the WMO weather code and is_day).
	// +optional
	Condition *string `json:"condition,omitempty"`

	// Temperature is the current air temperature in °C (2 m).
	// +optional
	Temperature *float64 `json:"temperature,omitempty"`

	// Humidity is the current relative humidity in percent (2 m).
	// +optional
	Humidity *int `json:"humidity,omitempty"`

	// Pressure is the current surface pressure in hPa.
	// +optional
	Pressure *float64 `json:"pressure,omitempty"`

	// WindSpeed is the current wind speed in km/h (10 m).
	// +optional
	WindSpeed *float64 `json:"windSpeed,omitempty"`

	// WindBearing is the current wind direction in degrees (10 m).
	// +optional
	WindBearing *int `json:"windBearing,omitempty"`

	// ForecastDaily is the daily forecast, one entry per day starting
	// today.
	// +optional
	ForecastDaily []ForecastDay `json:"forecastDaily,omitempty"`
}

// A WeatherSpec defines the desired state of a Weather.
type WeatherSpec struct {
	xpv2.ManagedResourceSpec `json:",inline"`
	ForProvider              WeatherParameters `json:"forProvider"`
}

// A WeatherStatus represents the observed state of a Weather.
type WeatherStatus struct {
	xpv2.ManagedResourceStatus `json:",inline"`
	AtProvider                 WeatherObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true

// A Weather is the current weather and daily forecast for one configured
// location, observed from the free Open-Meteo forecast API.
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="DEVICE",type="string",JSONPath=".metadata.annotations.crossplane\\.io/external-name"
// +kubebuilder:printcolumn:name="CONDITION",type="string",JSONPath=".status.atProvider.condition"
// +kubebuilder:printcolumn:name="TEMP",type="number",JSONPath=".status.atProvider.temperature"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced,categories={crossplane,managed,openmeteo,homeplane}
type Weather struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   WeatherSpec   `json:"spec"`
	Status WeatherStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// WeatherList contains a list of Weathers.
type WeatherList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Weather `json:"items"`
}
