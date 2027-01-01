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

// Package base holds plumbing shared by the managed resource controllers.
package base

import (
	"context"

	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/crossplane/crossplane-runtime/v2/pkg/errors"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"

	"github.com/homeplane-io/provider-openmeteo/apis/v1alpha1"
)

const (
	errGetPC  = "cannot get ProviderConfig"
	errGetCPC = "cannot get ClusterProviderConfig"
)

// ConfigFor resolves the ProviderConfigSpec a managed resource references.
// The config carries the location and the polling cadence, and anchors
// usage tracking; the live weather itself comes from the Poller, which the
// DRA claim-status syncer shares without a managed-resource context.
func ConfigFor(ctx context.Context, kube client.Client, mg resource.ModernManaged) (v1alpha1.ProviderConfigSpec, error) {
	ref := mg.GetProviderConfigReference()
	if ref == nil {
		return v1alpha1.ProviderConfigSpec{}, errors.New("no providerConfigRef")
	}

	switch ref.Kind {
	case v1alpha1.ClusterProviderConfigKind:
		cpc := &v1alpha1.ClusterProviderConfig{}
		if err := kube.Get(ctx, types.NamespacedName{Name: ref.Name}, cpc); err != nil {
			return v1alpha1.ProviderConfigSpec{}, errors.Wrap(err, errGetCPC)
		}
		return cpc.Spec, nil
	default: // "" defaults to the namespaced kind, like the template does.
		pc := &v1alpha1.ProviderConfig{}
		if err := kube.Get(ctx, types.NamespacedName{Name: ref.Name, Namespace: mg.GetNamespace()}, pc); err != nil {
			return v1alpha1.ProviderConfigSpec{}, errors.Wrap(err, errGetPC)
		}
		return pc.Spec, nil
	}
}
