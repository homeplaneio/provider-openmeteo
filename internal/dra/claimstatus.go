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
	"context"
	"time"

	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/crossplane-runtime/v2/pkg/controller"

	"github.com/homeplaneio/homeplane-runtime/contract"
	hpdra "github.com/homeplaneio/homeplane-runtime/dra"

	"github.com/homeplane-io/provider-openmeteo/internal/openmeteo"
)

// resyncInterval is how often an allocated claim is re-polled. Reads are
// in-memory (the Poller holds the last snapshot), so this is cheap; a
// fresh forecast additionally nudges every claim immediately.
const resyncInterval = 60 * time.Second

// A State is the subset of openmeteo.Poller the claim-status syncer needs.
type State interface {
	Snapshot() (openmeteo.Snapshot, bool)
	Reachable() bool
	LastError() string
}

// SetupClaimStatus adds the generic claim-status controller with the
// Open-Meteo weather reader. The returned Nudger re-enqueues every claim;
// the Poller calls it after each fetch so claims see a new forecast at
// poll latency, not resync latency.
//
// RBAC: needs get/list/watch on resourceclaims and update/patch on
// resourceclaims/status (see examples/install/rbac.yaml).
func SetupClaimStatus(mgr ctrl.Manager, o controller.Options, state State) (*hpdra.Nudger, error) {
	return hpdra.SetupClaimStatus(mgr, o, Driver, &reader{state: state}, hpdra.ClaimStatusOptions{Resync: resyncInterval})
}

// reader builds the flat weather payload for one allocated location.
// While the API is unreachable the last snapshot (in memory, or carried
// forward from the claim's previous data after a restart) is kept — stale
// weather beats no weather — with the Reachable condition flipped to
// False.
type reader struct {
	state State
}

func (r *reader) ReadStatus(_ context.Context, dev hpdra.ResolvedDevice, prev contract.Data) (contract.Data, hpdra.Health, error) {
	id, kind := dev.ID(), string(dev.Kind())

	payload := contract.Data{keyKind: kind, keyAddress: id}
	if snap, ok := r.state.Snapshot(); ok && snap.ID == id {
		payload = weatherData(kind, id, snap)
	} else {
		payload.CarryAll(prev)
	}

	health := hpdra.Health{Reachable: r.state.Reachable()}
	if !health.Reachable {
		health.Reason = "FetchFailed"
		health.Message = r.state.LastError()
	}
	return payload, health, nil
}

// weatherData builds the flat contract payload from one snapshot. Daily
// entries use the daytime condition variant: a forecast day has no
// day/night split.
func weatherData(kind, address string, snap openmeteo.Snapshot) contract.Data {
	daily := make([]map[string]any, 0, len(snap.Days))
	for _, d := range snap.Days {
		daily = append(daily, map[string]any{
			"time":                     d.Time,
			"condition":                openmeteo.Condition(d.WeatherCode, true),
			"temperature":              d.TemperatureMax,
			"templow":                  d.TemperatureMin,
			"precipitation":            d.PrecipitationSum,
			"precipitationProbability": d.PrecipitationProbability,
			"windSpeed":                d.WindSpeedMax,
		})
	}
	return contract.Data{
		keyKind:         kind,
		keyAddress:      address,
		"condition":     openmeteo.Condition(snap.Current.WeatherCode, snap.Current.IsDay == 1),
		"temperature":   snap.Current.Temperature,
		"humidity":      snap.Current.Humidity,
		"pressure":      snap.Current.SurfacePressure,
		"windSpeed":     snap.Current.WindSpeed,
		"windBearing":   snap.Current.WindDirection,
		"forecastDaily": daily,
	}
}
