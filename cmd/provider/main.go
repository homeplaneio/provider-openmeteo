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

package main

import (
	"time"

	"github.com/alecthomas/kingpin/v2"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/homeplaneio/homeplane-runtime/bootstrap"
	hpdra "github.com/homeplaneio/homeplane-runtime/dra"

	"github.com/homeplane-io/provider-openmeteo/apis"
	openmeteoctrl "github.com/homeplane-io/provider-openmeteo/internal/controller"
	"github.com/homeplane-io/provider-openmeteo/internal/dra"
	"github.com/homeplane-io/provider-openmeteo/internal/openmeteo"
	"github.com/homeplane-io/provider-openmeteo/internal/version"
)

func main() {
	var weatherPoll *time.Duration
	bootstrap.Run(bootstrap.Options{
		Name:        "provider-openmeteo",
		Description: "Open-Meteo weather support for Crossplane / Homeplane.",
		Version:     version.Version,
		Schemes:     []func(*runtime.Scheme) error{apis.AddToScheme},
		Flags: func(app *kingpin.Application) {
			weatherPoll = app.Flag("openmeteo-poll", "Default interval for polling the Open-Meteo forecast endpoint.").Default("15m").Envar("OPENMETEO_POLL").Duration()
		},
		Setup: func(a bootstrap.SetupArgs) error {
			// Open-Meteo needs no API key: the config source only resolves
			// the configured location and poll cadence from the
			// ClusterProviderConfig.
			cfgSource := openmeteo.NewKubeConfigSource(a.Manager.GetClient())
			cloud := openmeteo.NewClient()

			// The poller is the single API reader: one forecast fetch per
			// interval (first one immediately on start). Controllers, the
			// DRA publisher and the claim-status syncer all read it.
			poller := openmeteo.NewPoller(cloud, cfgSource, *weatherPoll, a.Logger.WithValues("component", "poller"))
			if err := a.Manager.Add(poller); err != nil {
				return err
			}

			publisher := hpdra.NewPublisher(a.Manager.GetClient(), dra.Driver, dra.Inventory(poller), a.Logger.WithValues("component", "dra"), hpdra.PublisherOptions{})
			if err := a.Manager.Add(publisher); err != nil {
				return err
			}

			nudger, err := openmeteoctrl.SetupGated(a.Manager, a.Options, poller)
			if err != nil {
				return err
			}
			poller.SetOnUpdate(func() {
				publisher.Trigger()
				nudger.All()
			})
			return nil
		},
	})
}
