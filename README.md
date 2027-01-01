# provider-openmeteo

A native [Crossplane](https://crossplane.io) v2 provider **and DRA driver**
for **weather data** via the free **[Open-Meteo](https://open-meteo.com)
forecast API** (no API key, no account). Part of
[Homeplane](https://homeplane.io) — Kubernetes-native home automation.

- The configured location is published as a **ResourceSlice**
  (`resource.k8s.io/v1`, driver `openmeteo.homeplane.io`), one DRA
  `weather` device.
- `Weather` **namespaced managed resources** are observe-only: current
  conditions (HA condition names like `sunny` / `rainy` / `clear-night`,
  derived from the WMO weather code and `is_day`) plus a daily forecast.
  The live weather is also written into
  `ResourceClaim.status.devices[].data` for claims allocated against this
  driver, which is what homeplane rules and the UI read.
- One **GET per poll** (default every 900 s — the upstream model updates
  roughly every 15 minutes) fetches both the current block and the daily
  forecast. Units are Open-Meteo's defaults and stay that way: **°C, km/h,
  hPa, mm**.

## How it works

Open-Meteo's non-commercial tier is free and keyless, so there is no
credentials secret — the configuration is just the location and the
polling cadence. The provider only ever reads; there is nothing to write
back.

The configured location is the one published device. Its
`homeplane.io/id` / `homeplane.io/address` is the stable `"<lat>,<lon>"`
of the location (also the `Weather` MR's external-name),
`homeplane.io/model` is `Open-Meteo`, and `homeplane.io/name` is the
configured location name (default `home`). A claim selects it with:

```yaml
spec:
  deviceSelector:
    cel: >-
      device.attributes["homeplane.io"].kind == "weather"
```

Each poll writes the flat contract payload into the claim, matching the
MR's `status.atProvider`:

```json
{
  "kind": "weather",
  "address": "49.85,8.63",
  "condition": "rainy",
  "temperature": 11.4,
  "humidity": 82,
  "pressure": 1007.2,
  "windSpeed": 14.8,
  "windBearing": 230,
  "forecastDaily": [
    {
      "time": "2026-12-18",
      "condition": "rainy",
      "temperature": 12.3,
      "templow": 6.1,
      "precipitation": 4.2,
      "precipitationProbability": 85,
      "windSpeed": 22.7
    }
  ]
}
```

## Installation

### Via the Homeplane Platform (recommended)

Add an `Integration` for the provider:

```yaml
apiVersion: install.homeplane.io/v1alpha1
kind: Integration
metadata:
  name: openmeteo
spec:
  package: ghcr.io/homeplaneio/provider-openmeteo:v1.0.0
  connection:
    location:
      name: home
      latitude: 49.85
      longitude: 8.63
    pollSeconds: 900
    forecastDays: 7
```

and claim the weather with a `Weather` XR:

```yaml
apiVersion: homeplane.io/v1alpha1
kind: Weather
metadata:
  name: home
  namespace: default
spec:
  deviceSelector:
    cel: >-
      device.attributes["homeplane.io"].kind == "weather"
```

### Standalone / local development

```sh
make install-crds        # kubectl apply -f package/crds
make run                 # runs against the current kubecontext
kubectl apply -f examples/provider/config.yaml   # ClusterProviderConfig "cloud"
kubectl get resourceslices                        # the location appears
kubectl apply -f examples/devices/
kubectl get weathers -A -w
```

## Configuration

```yaml
apiVersion: openmeteo.homeplane.io/v1alpha1
kind: ClusterProviderConfig
metadata:
  name: cloud
spec:
  location:
    name: home          # published as homeplane.io/name (default "home")
    latitude: 49.85
    longitude: 8.63
  pollSeconds: 900      # forecast refresh (60-86400)
  forecastDays: 7       # daily entries, today included (1-16)
```

## Notes

- While the API is unreachable the last snapshot is carried forward
  (stale weather beats no weather) with the `Reachable` condition flipped
  to `False` and the fetch error in its message.
- Respect the upstream fair-use policy — the default poll rate is ~96
  calls/day.
- Hourly forecasts and more variables (UV index, apparent temperature,
  …) are deliberately not modeled; the daily forecast is what the
  homeplane UI's weather card renders.

## License

Apache-2.0
