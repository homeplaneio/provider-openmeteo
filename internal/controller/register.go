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

// Package controller registers all Open-Meteo controllers.
package controller

import (
	"github.com/crossplane/crossplane-runtime/v2/pkg/controller"
	ctrl "sigs.k8s.io/controller-runtime"

	hpdra "github.com/homeplaneio/homeplane-runtime/dra"

	"github.com/homeplane-io/provider-openmeteo/internal/controller/config"
	"github.com/homeplane-io/provider-openmeteo/internal/controller/weatherctrl"
	"github.com/homeplane-io/provider-openmeteo/internal/dra"
	"github.com/homeplane-io/provider-openmeteo/internal/openmeteo"
)

// SetupGated creates all Open-Meteo controllers with safe-start support and
// adds them to the supplied manager. It returns the claim-status Nudger
// for the poller's on-update hook.
func SetupGated(mgr ctrl.Manager, o controller.Options, state *openmeteo.Poller) (*hpdra.Nudger, error) {
	if err := config.Setup(mgr, o); err != nil {
		return nil, err
	}
	nudger, err := dra.SetupClaimStatus(mgr, o, state)
	if err != nil {
		return nil, err
	}
	return nudger, weatherctrl.SetupGated(mgr, o, state)
}
