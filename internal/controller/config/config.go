/*
Copyright 2020 The Crossplane Authors.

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

package config

import (
	"github.com/crossplane/crossplane-runtime/v2/pkg/controller"
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/homeplaneio/homeplane-runtime/providerconfig"

	"github.com/homeplane-io/provider-openmeteo/apis/v1alpha1"
)

// Setup adds controllers that reconcile ProviderConfigs by accounting for
// their current usage.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	return providerconfig.Setup(mgr, o, providerconfig.Kinds{
		ProviderConfig:        &v1alpha1.ProviderConfig{},
		ClusterProviderConfig: &v1alpha1.ClusterProviderConfig{},
		ProviderConfigUsage:   &v1alpha1.ProviderConfigUsage{},

		ProviderConfigGroupKind:        v1alpha1.ProviderConfigGroupKind,
		ClusterProviderConfigGroupKind: v1alpha1.ClusterProviderConfigGroupKind,
		ProviderConfigKind:             v1alpha1.ProviderConfigKind,
		ClusterProviderConfigKind:      v1alpha1.ClusterProviderConfigKind,

		ProviderConfigGroupVersionKind:          v1alpha1.ProviderConfigGroupVersionKind,
		ClusterProviderConfigGroupVersionKind:   v1alpha1.ClusterProviderConfigGroupVersionKind,
		ProviderConfigUsageGroupVersionKind:     v1alpha1.ProviderConfigUsageGroupVersionKind,
		ProviderConfigUsageListGroupVersionKind: v1alpha1.ProviderConfigUsageListGroupVersionKind,
	})
}
