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

// Package weatherctrl reconciles Weather managed resources against the
// Open-Meteo API. A Weather is observe-only: the Poller holds the last
// forecast snapshot for the configured location and Observe copies it into
// status. There is nothing to create, update or delete upstream.
package weatherctrl

import (
	"context"

	"github.com/crossplane/crossplane-runtime/v2/pkg/controller"
	"github.com/crossplane/crossplane-runtime/v2/pkg/errors"
	"github.com/crossplane/crossplane-runtime/v2/pkg/event"
	"github.com/crossplane/crossplane-runtime/v2/pkg/feature"
	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/ratelimiter"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	"github.com/crossplane/crossplane-runtime/v2/pkg/statemetrics"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/homeplane-io/provider-openmeteo/apis/v1alpha1"
	"github.com/homeplane-io/provider-openmeteo/internal/controller/base"
	"github.com/homeplane-io/provider-openmeteo/internal/openmeteo"
)

const (
	errTrackPCUsage = "cannot track ProviderConfig usage"
	errNoDevice     = "no location id: set the crossplane.io/external-name annotation"
)

// A State is the subset of openmeteo.Poller the controller needs.
type State interface {
	Snapshot() (openmeteo.Snapshot, bool)
	Reachable() bool
}

// SetupGated adds a controller that reconciles Weather managed resources
// with safe-start support.
func SetupGated(mgr ctrl.Manager, o controller.Options, state State) error {
	o.Gate.Register(func() {
		if err := Setup(mgr, o, state); err != nil {
			panic(errors.Wrap(err, "cannot setup Weather controller"))
		}
	}, v1alpha1.WeatherGroupVersionKind)
	return nil
}

// Setup adds a controller that reconciles Weather managed resources.
func Setup(mgr ctrl.Manager, o controller.Options, state State) error {
	name := managed.ControllerName(v1alpha1.WeatherGroupKind)

	opts := []managed.ReconcilerOption{
		managed.WithTypedExternalConnector[*v1alpha1.Weather](&connector{
			kube:  mgr.GetClient(),
			usage: resource.NewProviderConfigUsageTracker(mgr.GetClient(), &v1alpha1.ProviderConfigUsage{}),
			state: state,
		}),
		managed.WithLogger(o.Logger.WithValues("controller", name)),
		managed.WithPollInterval(o.PollInterval),
		managed.WithRecorder(event.NewAPIRecorder(mgr.GetEventRecorderFor(name))), //nolint:staticcheck // TODO(jbw976) Crossplane needs to update to the new events API, see https://github.com/crossplane/crossplane/issues/7152
	}

	if o.Features.Enabled(feature.EnableBetaManagementPolicies) {
		opts = append(opts, managed.WithManagementPolicies())
	}
	if o.MetricOptions != nil {
		opts = append(opts, managed.WithMetricRecorder(o.MetricOptions.MRMetrics))
	}
	if o.MetricOptions != nil && o.MetricOptions.MRStateMetrics != nil {
		stateMetricsRecorder := statemetrics.NewMRStateRecorder(
			mgr.GetClient(), o.Logger, o.MetricOptions.MRStateMetrics, &v1alpha1.WeatherList{}, o.MetricOptions.PollStateMetricInterval,
		)
		if err := mgr.Add(stateMetricsRecorder); err != nil {
			return errors.Wrap(err, "cannot register MR state metrics recorder for kind v1alpha1.WeatherList")
		}
	}

	r := managed.NewReconciler(mgr, resource.ManagedKind(v1alpha1.WeatherGroupVersionKind), opts...)

	return ctrl.NewControllerManagedBy(mgr).
		Named(name).
		WithOptions(o.ForControllerRuntime()).
		WithEventFilter(resource.DesiredStateChanged()).
		For(&v1alpha1.Weather{}).
		Complete(ratelimiter.NewReconciler(name, r, o.GlobalRateLimiter))
}

type connector struct {
	kube  client.Client
	usage *resource.ProviderConfigUsageTracker
	state State
}

// Connect validates the referenced provider config and tracks its usage.
func (c *connector) Connect(ctx context.Context, cr *v1alpha1.Weather) (managed.TypedExternalClient[*v1alpha1.Weather], error) {
	if err := c.usage.Track(ctx, cr); err != nil {
		return nil, errors.Wrap(err, errTrackPCUsage)
	}
	if _, err := base.ConfigFor(ctx, c.kube, cr); err != nil {
		return nil, err
	}
	return &external{state: c.state}, nil
}

type external struct {
	state State
}

func (e *external) Observe(_ context.Context, cr *v1alpha1.Weather) (managed.ExternalObservation, error) {
	// Deleting the managed resource never touches anything upstream.
	if meta.WasDeleted(cr) {
		return managed.ExternalObservation{ResourceExists: false}, nil
	}

	id := meta.GetExternalName(cr)
	if id == "" {
		return managed.ExternalObservation{}, errors.New(errNoDevice)
	}

	snap, ok := e.state.Snapshot()
	if !ok {
		// Not (yet) fetched. Treated as a poll problem, not as a deleted
		// resource: an API hiccup must not make the weather look like it
		// needs creating.
		return managed.ExternalObservation{}, errors.Errorf("weather for %s not fetched from Open-Meteo (yet)", id)
	}
	if snap.ID != id {
		return managed.ExternalObservation{}, errors.Errorf("device %s is not the configured location %s", id, snap.ID)
	}

	observe(&cr.Status.AtProvider, snap)
	cr.SetConditions(xpv2.Available())

	// Observe-only: there is no desired state to drift from.
	return managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}, nil
}

// observe copies the poller snapshot into the observation. Daily entries
// use the daytime condition variant: a forecast day has no day/night split.
func observe(obs *v1alpha1.WeatherObservation, snap openmeteo.Snapshot) {
	cur := snap.Current
	condition := openmeteo.Condition(cur.WeatherCode, cur.IsDay == 1)
	obs.Condition = &condition
	obs.Temperature = &cur.Temperature
	obs.Humidity = &cur.Humidity
	obs.Pressure = &cur.SurfacePressure
	obs.WindSpeed = &cur.WindSpeed
	obs.WindBearing = &cur.WindDirection

	obs.ForecastDaily = make([]v1alpha1.ForecastDay, 0, len(snap.Days))
	for _, d := range snap.Days {
		obs.ForecastDaily = append(obs.ForecastDaily, v1alpha1.ForecastDay{
			Time:                     d.Time,
			Condition:                openmeteo.Condition(d.WeatherCode, true),
			Temperature:              d.TemperatureMax,
			TempLow:                  d.TemperatureMin,
			Precipitation:            d.PrecipitationSum,
			PrecipitationProbability: d.PrecipitationProbability,
			WindSpeed:                d.WindSpeedMax,
		})
	}
}

// Create is unreachable in practice: Observe only reports the resource as
// missing after deletion, where the reconciler skips Create.
func (e *external) Create(_ context.Context, _ *v1alpha1.Weather) (managed.ExternalCreation, error) {
	return managed.ExternalCreation{}, nil
}

// Update is a no-op: a Weather has no desired state.
func (e *external) Update(_ context.Context, _ *v1alpha1.Weather) (managed.ExternalUpdate, error) {
	return managed.ExternalUpdate{}, nil
}

// Delete is a no-op: deleting the managed resource does not touch the API.
func (e *external) Delete(_ context.Context, _ *v1alpha1.Weather) (managed.ExternalDelete, error) {
	return managed.ExternalDelete{}, nil
}

func (e *external) Disconnect(_ context.Context) error { return nil }
