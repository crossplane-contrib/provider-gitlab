/*
Copyright 2021 The Crossplane Authors.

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

package v1alpha1

import (
	"reflect"

	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/scheme"
)

// Package type metadata.
const (
	KubernetesGroup = "groups.gitlab.m.crossplane.io"
	Version         = "v1alpha1"
)

var (
	// SchemeGroupVersion is group version used to register these objects
	SchemeGroupVersion = schema.GroupVersion{Group: KubernetesGroup, Version: Version}

	// SchemeBuilder is used to add go types to the GroupVersionKind scheme
	SchemeBuilder = &scheme.Builder{GroupVersion: SchemeGroupVersion}
)

// GroupGitLab type metadata
var (
	GroupKind                       = reflect.TypeOf(Group{}).Name()
	GroupKubernetesGroupKind        = schema.GroupKind{Group: KubernetesGroup, Kind: GroupKind}.String()
	GroupKindAPIVersion             = GroupKind + "." + SchemeGroupVersion.String()
	GroupKubernetesGroupVersionKind = SchemeGroupVersion.WithKind(GroupKind)
)

// MemberGitLab type metadata
var (
	MemberKind                       = reflect.TypeOf(Member{}).Name()
	MemberKubernetesGroupKind        = schema.GroupKind{Group: KubernetesGroup, Kind: MemberKind}.String()
	MemberKindAPIVersion             = MemberKind + "." + SchemeGroupVersion.String()
	MemberKubernetesGroupVersionKind = SchemeGroupVersion.WithKind(MemberKind)
)

// SamlGroupLink type metadata
var (
	SamlGroupLinkKind             = reflect.TypeOf(SamlGroupLink{}).Name()
	SamlGroupLinkGroupKind        = schema.GroupKind{Group: KubernetesGroup, Kind: SamlGroupLinkKind}.String()
	SamlGroupLinkKindAPIVersion   = SamlGroupLinkKind + "." + SchemeGroupVersion.String()
	SamlGroupLinkGroupVersionKind = SchemeGroupVersion.WithKind(SamlGroupLinkKind)
)

// LdapGroupLink type metadata
var (
	LdapGroupLinkKind             = reflect.TypeOf(LdapGroupLink{}).Name()
	LdapGroupLinkGroupKind        = schema.GroupKind{Group: KubernetesGroup, Kind: LdapGroupLinkKind}.String()
	LdapGroupLinkKindAPIVersion   = LdapGroupLinkKind + "." + SchemeGroupVersion.String()
	LdapGroupLinkGroupVersionKind = SchemeGroupVersion.WithKind(LdapGroupLinkKind)
)

// Deploy Token type metadata
var (
	DeployTokenKind             = reflect.TypeOf(DeployToken{}).Name()
	DeployTokenGroupKind        = schema.GroupKind{Group: KubernetesGroup, Kind: DeployTokenKind}.String()
	DeployTokenKindAPIVersion   = DeployTokenKind + "." + SchemeGroupVersion.String()
	DeployTokenGroupVersionKind = SchemeGroupVersion.WithKind(DeployTokenKind)
)

// Access Token type metadata
var (
	AccessTokenKind             = reflect.TypeOf(AccessToken{}).Name()
	AccessTokenGroupKind        = schema.GroupKind{Group: KubernetesGroup, Kind: AccessTokenKind}.String()
	AccessTokenKindAPIVersion   = AccessTokenKind + "." + SchemeGroupVersion.String()
	AccessTokenGroupVersionKind = SchemeGroupVersion.WithKind(AccessTokenKind)
)

// Badge type metadata
var (
	BadgeKind             = reflect.TypeOf(Badge{}).Name()
	BadgeGroupKind        = schema.GroupKind{Group: KubernetesGroup, Kind: BadgeKind}.String()
	BadgeKindAPIVersion   = BadgeKind + "." + SchemeGroupVersion.String()
	BadgeGroupVersionKind = SchemeGroupVersion.WithKind(BadgeKind)
)

// Label type metadata
var (
	LabelKind             = reflect.TypeOf(Label{}).Name()
	LabelGroupKind        = schema.GroupKind{Group: KubernetesGroup, Kind: LabelKind}.String()
	LabelKindAPIVersion   = LabelKind + "." + SchemeGroupVersion.String()
	LabelGroupVersionKind = SchemeGroupVersion.WithKind(LabelKind)
)

// Variable type metadata
var (
	VariableKind             = reflect.TypeOf(Variable{}).Name()
	VariableGroupKind        = schema.GroupKind{Group: KubernetesGroup, Kind: VariableKind}.String()
	VariableKindAPIVersion   = VariableKind + "." + SchemeGroupVersion.String()
	VariableGroupVersionKind = SchemeGroupVersion.WithKind(VariableKind)
)

var (
	RunnerKind             = reflect.TypeOf(Runner{}).Name()
	RunnerGroupKind        = schema.GroupKind{Group: KubernetesGroup, Kind: RunnerKind}.String()
	RunnerKindAPIVersion   = RunnerKind + "." + SchemeGroupVersion.String()
	RunnerGroupVersionKind = SchemeGroupVersion.WithKind(RunnerKind)
)

// ServiceAccount type metadata
var (
	ServiceAccountKind             = reflect.TypeOf(ServiceAccount{}).Name()
	ServiceAccountGroupKind        = schema.GroupKind{Group: KubernetesGroup, Kind: ServiceAccountKind}.String()
	ServiceAccountKindAPIVersion   = ServiceAccountKind + "." + SchemeGroupVersion.String()
	ServiceAccountGroupVersionKind = SchemeGroupVersion.WithKind(ServiceAccountKind)
)

// ServiceAccountAccessToken type metadata
var (
	ServiceAccountAccessTokenKind             = reflect.TypeOf(ServiceAccountAccessToken{}).Name()
	ServiceAccountAccessTokenGroupKind        = schema.GroupKind{Group: KubernetesGroup, Kind: ServiceAccountAccessTokenKind}.String()
	ServiceAccountAccessTokenKindAPIVersion   = ServiceAccountAccessTokenKind + "." + SchemeGroupVersion.String()
	ServiceAccountAccessTokenGroupVersionKind = SchemeGroupVersion.WithKind(ServiceAccountAccessTokenKind)
)

// Hook type metadata
var (
	HookKind             = reflect.TypeOf(Hook{}).Name()
	HookGroupKind        = schema.GroupKind{Group: KubernetesGroup, Kind: HookKind}.String()
	HookKindAPIVersion   = HookKind + "." + SchemeGroupVersion.String()
	HookGroupVersionKind = SchemeGroupVersion.WithKind(HookKind)
)

// IntegrationHarbor type metadata
var (
	IntegrationHarborKind             = reflect.TypeOf(IntegrationHarbor{}).Name()
	IntegrationHarborGroupKind        = schema.GroupKind{Group: KubernetesGroup, Kind: IntegrationHarborKind}.String()
	IntegrationHarborKindAPIVersion   = IntegrationHarborKind + "." + SchemeGroupVersion.String()
	IntegrationHarborGroupVersionKind = SchemeGroupVersion.WithKind(IntegrationHarborKind)
)

// IntegrationMattermost type metadata
var (
	IntegrationMattermostKind             = reflect.TypeOf(IntegrationMattermost{}).Name()
	IntegrationMattermostGroupKind        = schema.GroupKind{Group: KubernetesGroup, Kind: IntegrationMattermostKind}.String()
	IntegrationMattermostKindAPIVersion   = IntegrationMattermostKind + "." + SchemeGroupVersion.String()
	IntegrationMattermostGroupVersionKind = SchemeGroupVersion.WithKind(IntegrationMattermostKind)
)

// GroupShare type metadata
var (
	GroupShareKind             = reflect.TypeOf(GroupShare{}).Name()
	GroupShareGroupKind        = schema.GroupKind{Group: KubernetesGroup, Kind: GroupShareKind}.String()
	GroupShareKindAPIVersion   = GroupShareKind + "." + SchemeGroupVersion.String()
	GroupShareGroupVersionKind = SchemeGroupVersion.WithKind(GroupShareKind)
)

func init() {
	SchemeBuilder.Register(&Group{}, &GroupList{})
	SchemeBuilder.Register(&Member{}, &MemberList{})
	SchemeBuilder.Register(&AccessToken{}, &AccessTokenList{})
	SchemeBuilder.Register(&DeployToken{}, &DeployTokenList{})
	SchemeBuilder.Register(&Variable{}, &VariableList{})
	SchemeBuilder.Register(&SamlGroupLink{}, &SamlGroupLinkList{})
	SchemeBuilder.Register(&LdapGroupLink{}, &LdapGroupLinkList{})
	SchemeBuilder.Register(&Runner{}, &RunnerList{})
	SchemeBuilder.Register(&Badge{}, &BadgeList{})
	SchemeBuilder.Register(&ServiceAccount{}, &ServiceAccountList{})
	SchemeBuilder.Register(&ServiceAccountAccessToken{}, &ServiceAccountAccessTokenList{})
	SchemeBuilder.Register(&Hook{}, &HookList{})
	SchemeBuilder.Register(&IntegrationHarbor{}, &IntegrationHarborList{})
	SchemeBuilder.Register(&IntegrationMattermost{}, &IntegrationMattermostList{})
	SchemeBuilder.Register(&GroupShare{}, &GroupShareList{})
	SchemeBuilder.Register(&Label{}, &LabelList{})
}
