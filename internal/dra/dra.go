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

// Package dra publishes the configured Open-Meteo location as a DRA
// `weather` device and writes its live forecast into allocated
// ResourceClaims. The generic driver side (slice publishing, the claim
// reconciler) comes from homeplane-runtime; this package supplies only
// the Open-Meteo specifics: the location inventory and the weather
// payload.
package dra

import (
	"context"

	resourceapi "k8s.io/api/resource/v1"

	"github.com/homeplaneio/homeplane-runtime/contract"
	hpdra "github.com/homeplaneio/homeplane-runtime/dra"
)

// Driver is this provider's DRA identity: driver name
// "openmeteo.homeplane.io", pool label "openmeteo.homeplane.io/pool".
var Driver = hpdra.Driver{Vendor: "openmeteo"}

// Pool is the single DRA pool: one configured location, one cloud API.
const Pool = "cloud"

// Flat contract payload keys written to the claim status.
const (
	keyKind    = contract.KeyKind
	keyAddress = contract.KeyAddress
)

// A Discoverer is the subset of openmeteo.Poller the publisher needs.
type Discoverer interface {
	Location() (id, name string, ok bool)
}

// Inventory derives the single DRA weather device for the configured
// location. Empty until the provider config has been read once (the
// publisher's never-wipe rule keeps existing slices meanwhile).
func Inventory(disco Discoverer) hpdra.Inventory {
	return hpdra.SinglePool(Pool, func(context.Context) ([]resourceapi.Device, error) {
		id, name, ok := disco.Location()
		if !ok {
			return nil, nil
		}
		return []resourceapi.Device{
			hpdra.NewDevice(Driver.DeviceName(name)).
				Kind(contract.KindWeather).
				ID(id).
				Address(id).
				Model("Open-Meteo").
				Name(name).
				Build(),
		}, nil
	})
}
