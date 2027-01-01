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

	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/crossplane/crossplane-runtime/v2/pkg/errors"

	"github.com/homeplane-io/provider-openmeteo/apis/v1alpha1"
)

// defaultConfigName is the conventional ClusterProviderConfig name on the
// homeplane platform for cloud-backed providers.
const defaultConfigName = "cloud"

// A KubeConfigSource resolves the location and polling cadence from the
// ClusterProviderConfig. Open-Meteo needs no credentials, so unlike the
// other cloud providers there is no secret to read — the config spec is
// the whole configuration.
type KubeConfigSource struct {
	kube client.Client
}

// NewKubeConfigSource returns a KubeConfigSource reading through the given
// client.
func NewKubeConfigSource(kube client.Client) *KubeConfigSource {
	return &KubeConfigSource{kube: kube}
}

// ConfigSpec finds the ClusterProviderConfig to poll for: "cloud" by
// convention, else any existing one.
func (s *KubeConfigSource) ConfigSpec(ctx context.Context) (v1alpha1.ProviderConfigSpec, error) {
	cpc := &v1alpha1.ClusterProviderConfig{}
	err := s.kube.Get(ctx, types.NamespacedName{Name: defaultConfigName}, cpc)
	if err == nil {
		return cpc.Spec, nil
	}
	if !kerrors.IsNotFound(err) {
		return v1alpha1.ProviderConfigSpec{}, errors.Wrap(err, "cannot get ClusterProviderConfig")
	}
	list := &v1alpha1.ClusterProviderConfigList{}
	if err := s.kube.List(ctx, list); err != nil {
		return v1alpha1.ProviderConfigSpec{}, errors.Wrap(err, "cannot list ClusterProviderConfigs")
	}
	if len(list.Items) == 0 {
		return v1alpha1.ProviderConfigSpec{}, errors.Errorf("no ClusterProviderConfig %q (or any other) found", defaultConfigName)
	}
	return list.Items[0].Spec, nil
}
