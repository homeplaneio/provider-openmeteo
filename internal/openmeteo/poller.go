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

import (
	"context"
	"reflect"
	"strconv"
	"sync"
	"time"

	"github.com/crossplane/crossplane-runtime/v2/pkg/logging"

	"github.com/homeplane-io/provider-openmeteo/apis/v1alpha1"
)

// Defaults applied when the ClusterProviderConfig leaves the optional knobs
// unset (the CRD defaults match; these cover an unset field on an old
// object).
const (
	DefaultPollSeconds  = 900
	DefaultForecastDays = 7
	maxForecastDays     = 16
)

// A Day is one processed daily forecast entry (the parallel arrays of the
// API reply zipped into a struct).
type Day struct {
	// Time is the forecast day (YYYY-MM-DD, location-local).
	Time string
	// WeatherCode is the day's WMO weather code.
	WeatherCode int
	// TemperatureMax / TemperatureMin are the day's extremes in °C.
	TemperatureMax float64
	TemperatureMin float64
	// PrecipitationSum is the day's precipitation in mm.
	PrecipitationSum float64
	// PrecipitationProbability is the day's maximum probability in percent.
	PrecipitationProbability int
	// WindSpeedMax is the day's maximum wind speed in km/h.
	WindSpeedMax float64
}

// A Snapshot is the last successfully fetched weather for the configured
// location — the single in-memory truth the controller, the DRA publisher
// and the claim-status syncer all read.
type Snapshot struct {
	// ID is the stable device id/address: "<lat>,<lon>" of the configured
	// location.
	ID string
	// Name is the friendly location name ("home" unless configured).
	Name string
	// Current is the current-weather block as fetched.
	Current Current
	// Days is the daily forecast, one entry per day starting today.
	Days []Day
	// FetchedAt is when this snapshot was fetched.
	FetchedAt time.Time
}

// A ConfigSource exposes the provider config so the poller can honor the
// configured location and poll cadence.
type ConfigSource interface {
	ConfigSpec(ctx context.Context) (v1alpha1.ProviderConfigSpec, error)
}

// An API is the subset of Client the poller calls.
type API interface {
	Forecast(ctx context.Context, latitude, longitude float64, forecastDays int) (*ForecastResponse, error)
}

// A Poller maintains the in-memory truth every other component reads: the
// latest forecast snapshot for the configured location, refreshed every
// PollSeconds. Centralizing the polling keeps the API call rate constant
// no matter how many MRs and claims exist — and the first fetch happens
// immediately on start, so a fresh provider is useful without waiting out
// a poll interval.
type Poller struct {
	client   API
	cfg      ConfigSource
	log      logging.Logger
	interval time.Duration
	now      func() time.Time

	onUpdate func()

	mu         sync.Mutex
	snap       *Snapshot
	locID      string
	locName    string
	lastErrMsg string
}

// NewPoller returns a Poller using the given client. The interval is the
// default; a ClusterProviderConfig's pollSeconds overrides it at runtime.
func NewPoller(client API, cfg ConfigSource, interval time.Duration, log logging.Logger) *Poller {
	return &Poller{
		client:   client,
		cfg:      cfg,
		log:      log,
		interval: interval,
		now:      time.Now,
	}
}

// SetOnUpdate registers a callback invoked (from the poll goroutine) after
// the snapshot or reachability changes — the DRA publisher and
// claim-status nudge hang off this.
func (p *Poller) SetOnUpdate(f func()) { p.onUpdate = f }

// Start implements manager.Runnable.
func (p *Poller) Start(ctx context.Context) error {
	tick := time.NewTicker(p.interval)
	defer tick.Stop()

	p.poll(ctx)
	p.refreshInterval(ctx, tick)
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
			p.poll(ctx)
			p.refreshInterval(ctx, tick)
		}
	}
}

// refreshInterval applies the pollSeconds override from the provider
// config, checked once per cycle.
func (p *Poller) refreshInterval(ctx context.Context, tick *time.Ticker) {
	spec, err := p.cfg.ConfigSpec(ctx)
	if err != nil {
		return
	}
	seconds := DefaultPollSeconds
	if spec.PollSeconds != nil {
		seconds = *spec.PollSeconds
	}
	if d := time.Duration(seconds) * time.Second; d != p.interval {
		p.interval = d
		tick.Reset(d)
	}
}

// poll fetches one forecast for the configured location. A failed fetch
// keeps the last snapshot (the claim syncer carries it forward with the
// Reachable condition flipped) rather than wiping it.
func (p *Poller) poll(ctx context.Context) {
	spec, err := p.cfg.ConfigSpec(ctx)
	if err != nil {
		p.setError("cannot read provider config", err)
		return
	}

	id := DeviceID(spec.Location.Latitude, spec.Location.Longitude)
	name := LocationName(spec.Location)
	p.mu.Lock()
	locChanged := p.locID != id || p.locName != name
	p.locID, p.locName = id, name
	p.mu.Unlock()
	if locChanged {
		p.notify() // republish the device under its new identity
	}

	days := DefaultForecastDays
	if spec.ForecastDays != nil {
		days = min(max(*spec.ForecastDays, 1), maxForecastDays)
	}

	res, err := p.client.Forecast(ctx, spec.Location.Latitude, spec.Location.Longitude, days)
	if err != nil {
		p.setError("cannot fetch Open-Meteo forecast", err)
		return
	}

	snap := snapshotOf(id, name, res, p.now())
	p.mu.Lock()
	changed := p.snap == nil || !equalSnapshots(*p.snap, snap)
	recovered := p.lastErrMsg != ""
	p.snap = &snap
	p.lastErrMsg = ""
	p.mu.Unlock()
	if changed || recovered {
		p.log.Info("weather updated", "location", name, "condition", Condition(snap.Current.WeatherCode, snap.Current.IsDay == 1), "temperature", snap.Current.Temperature)
		p.notify()
	}
}

// setError records a failed cycle. It logs an error only when it differs
// from the previous cycle's, so an outage does not flood the log at the
// poll rate; the reachability flip is still nudged out immediately.
func (p *Poller) setError(msg string, err error) {
	p.mu.Lock()
	same := p.lastErrMsg == err.Error()
	p.lastErrMsg = err.Error()
	p.mu.Unlock()
	if !same {
		p.log.Info(msg, "error", err)
		p.notify()
	}
}

func (p *Poller) notify() {
	if p.onUpdate != nil {
		p.onUpdate()
	}
}

// Snapshot returns the last successful fetch, false before the first one.
func (p *Poller) Snapshot() (Snapshot, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.snap == nil {
		return Snapshot{}, false
	}
	return *p.snap, true
}

// Reachable reports whether the most recent poll cycle succeeded.
func (p *Poller) Reachable() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.snap != nil && p.lastErrMsg == ""
}

// LastError returns the most recent cycle's error message, "" when the
// last cycle succeeded.
func (p *Poller) LastError() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.lastErrMsg
}

// Location returns the configured location's device id and name, false
// until the config has been read once. It is known even while the API is
// unreachable, so the DRA device never disappears on an outage.
func (p *Poller) Location() (id, name string, ok bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.locID, p.locName, p.locID != ""
}

// DeviceID is the stable external id of the location: "<lat>,<lon>".
func DeviceID(latitude, longitude float64) string {
	return strconv.FormatFloat(latitude, 'f', -1, 64) + "," + strconv.FormatFloat(longitude, 'f', -1, 64)
}

// LocationName is the friendly location name, defaulting to "home".
func LocationName(l v1alpha1.Location) string {
	if l.Name != nil && *l.Name != "" {
		return *l.Name
	}
	return "home"
}

// snapshotOf zips the API reply's parallel daily arrays into one Snapshot.
// Days missing any variable (the probability array can run short) are cut
// off rather than padded with zeros.
func snapshotOf(id, name string, res *ForecastResponse, at time.Time) Snapshot {
	d := res.Daily
	n := len(d.Time)
	for _, l := range []int{len(d.WeatherCode), len(d.TemperatureMax), len(d.TemperatureMin), len(d.PrecipitationSum), len(d.PrecipitationProbabilityMax), len(d.WindSpeedMax)} {
		n = min(n, l)
	}
	days := make([]Day, 0, n)
	for i := range n {
		days = append(days, Day{
			Time:                     d.Time[i],
			WeatherCode:              d.WeatherCode[i],
			TemperatureMax:           d.TemperatureMax[i],
			TemperatureMin:           d.TemperatureMin[i],
			PrecipitationSum:         d.PrecipitationSum[i],
			PrecipitationProbability: d.PrecipitationProbabilityMax[i],
			WindSpeedMax:             d.WindSpeedMax[i],
		})
	}
	return Snapshot{ID: id, Name: name, Current: res.Current, Days: days, FetchedAt: at}
}

// equalSnapshots compares everything but the fetch time, so an unchanged
// forecast does not nudge the cluster every poll.
func equalSnapshots(a, b Snapshot) bool {
	a.FetchedAt, b.FetchedAt = time.Time{}, time.Time{}
	return reflect.DeepEqual(a, b)
}
