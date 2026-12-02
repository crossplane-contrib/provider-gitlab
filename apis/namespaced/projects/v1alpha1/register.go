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
	Group   = "projects.gitlab.m.crossplane.io"
	Version = "v1alpha1"
)

var (
	// SchemeGroupVersion is group version used to register these objects
	SchemeGroupVersion = schema.GroupVersion{Group: Group, Version: Version}

	// SchemeBuilder is used to add go types to the GroupVersionKind scheme
	SchemeBuilder = &scheme.Builder{GroupVersion: SchemeGroupVersion}
)

// Project type metadata
var (
	ProjectKind             = reflect.TypeOf(Project{}).Name()
	ProjectGroupKind        = schema.GroupKind{Group: Group, Kind: ProjectKind}.String()
	ProjectKindAPIVersion   = ProjectKind + "." + SchemeGroupVersion.String()
	ProjectGroupVersionKind = SchemeGroupVersion.WithKind(ProjectKind)
)

// Hook type metadata
var (
	HookKind             = reflect.TypeOf(Hook{}).Name()
	HookGroupKind        = schema.GroupKind{Group: Group, Kind: HookKind}.String()
	HookKindAPIVersion   = HookKind + "." + SchemeGroupVersion.String()
	HookGroupVersionKind = SchemeGroupVersion.WithKind(HookKind)
)

// Member type metadata
var (
	MemberKind             = reflect.TypeOf(Member{}).Name()
	MemberGroupKind        = schema.GroupKind{Group: Group, Kind: MemberKind}.String()
	MemberKindAPIVersion   = MemberKind + "." + SchemeGroupVersion.String()
	MemberGroupVersionKind = SchemeGroupVersion.WithKind(MemberKind)
)

// Approval Rule type metadata
var (
	ApprovalRuleKind             = reflect.TypeOf(ApprovalRule{}).Name()
	ApprovalRuleGroupKind        = schema.GroupKind{Group: Group, Kind: MemberKind}.String()
	ApprovalRuleKindAPIVersion   = MemberKind + "." + SchemeGroupVersion.String()
	ApprovalRuleGroupVersionKind = SchemeGroupVersion.WithKind(ApprovalRuleKind)
)

// Deploy Token type metadata
var (
	DeployTokenKind             = reflect.TypeOf(DeployToken{}).Name()
	DeployTokenGroupKind        = schema.GroupKind{Group: Group, Kind: DeployTokenKind}.String()
	DeployTokenKindAPIVersion   = DeployTokenKind + "." + SchemeGroupVersion.String()
	DeployTokenGroupVersionKind = SchemeGroupVersion.WithKind(DeployTokenKind)
)

// Access Token type metadata
var (
	AccessTokenKind             = reflect.TypeOf(AccessToken{}).Name()
	AccessTokenGroupKind        = schema.GroupKind{Group: Group, Kind: AccessTokenKind}.String()
	AccessTokenKindAPIVersion   = AccessTokenKind + "." + SchemeGroupVersion.String()
	AccessTokenGroupVersionKind = SchemeGroupVersion.WithKind(AccessTokenKind)
)

// Variable type metadata
var (
	VariableKind             = reflect.TypeOf(Variable{}).Name()
	VariableGroupKind        = schema.GroupKind{Group: Group, Kind: VariableKind}.String()
	VariableKindAPIVersion   = VariableKind + "." + SchemeGroupVersion.String()
	VariableGroupVersionKind = SchemeGroupVersion.WithKind(VariableKind)
)

// RepositoryFile type metadata
var (
	RepositoryFileKind             = reflect.TypeOf(RepositoryFile{}).Name()
	RepositoryFileGroupKind        = schema.GroupKind{Group: Group, Kind: RepositoryFileKind}.String()
	RepositoryFileKindAPIVersion   = RepositoryFileKind + "." + SchemeGroupVersion.String()
	RepositoryFileGroupVersionKind = SchemeGroupVersion.WithKind(RepositoryFileKind)
)

// Deploy Key type metadata
var (
	DeployKeyKind             = reflect.TypeOf(DeployKey{}).Name()
	DeployKeyGroupKind        = schema.GroupKind{Group: Group, Kind: DeployKeyKind}.String()
	DeployKeyKindAPIVersion   = DeployKeyKind + "." + SchemeGroupVersion.String()
	DeployKeyGroupVersionKind = SchemeGroupVersion.WithKind(DeployKeyKind)
)

// Pipeline Sharing type metadata
var (
	PipelineScheduleKind             = reflect.TypeOf(PipelineSchedule{}).Name()
	PipelineScheduleGroupKind        = schema.GroupKind{Group: Group, Kind: PipelineScheduleKind}.String()
	PipelineScheduleKindAPIVersion   = PipelineScheduleKind + "." + SchemeGroupVersion.String()
	PipelineScheduleGroupVersionKind = SchemeGroupVersion.WithKind(PipelineScheduleKind)
)

var (
	RunnerKind             = reflect.TypeOf(Runner{}).Name()
	RunnerGroupKind        = schema.GroupKind{Group: Group, Kind: RunnerKind}.String()
	RunnerKindAPIVersion   = RunnerKind + "." + SchemeGroupVersion.String()
	RunnerGroupVersionKind = SchemeGroupVersion.WithKind(RunnerKind)
)

// Protected Branch type metadata
var (
	ProtectedBranchKind             = reflect.TypeOf(ProtectedBranch{}).Name()
	ProtectedBranchGroupKind        = schema.GroupKind{Group: Group, Kind: ProtectedBranchKind}.String()
	ProtectedBranchKindAPIVersion   = ProtectedBranchKind + "." + SchemeGroupVersion.String()
	ProtectedBranchGroupVersionKind = SchemeGroupVersion.WithKind(ProtectedBranchKind)
)

// Protected Tag type metadata
var (
	ProtectedTagKind             = reflect.TypeOf(ProtectedTag{}).Name()
	ProtectedTagGroupKind        = schema.GroupKind{Group: Group, Kind: ProtectedTagKind}.String()
	ProtectedTagKindAPIVersion   = ProtectedTagKind + "." + SchemeGroupVersion.String()
	ProtectedTagGroupVersionKind = SchemeGroupVersion.WithKind(ProtectedTagKind)
)

// Protected Environment type metadata
var (
	ProtectedEnvironmentKind             = reflect.TypeOf(ProtectedEnvironment{}).Name()
	ProtectedEnvironmentGroupKind        = schema.GroupKind{Group: Group, Kind: ProtectedEnvironmentKind}.String()
	ProtectedEnvironmentKindAPIVersion   = ProtectedEnvironmentKind + "." + SchemeGroupVersion.String()
	ProtectedEnvironmentGroupVersionKind = SchemeGroupVersion.WithKind(ProtectedEnvironmentKind)
)

// Badge type metadata
var (
	BadgeKind             = reflect.TypeOf(Badge{}).Name()
	BadgeGroupKind        = schema.GroupKind{Group: Group, Kind: BadgeKind}.String()
	BadgeKindAPIVersion   = BadgeKind + "." + SchemeGroupVersion.String()
	BadgeGroupVersionKind = SchemeGroupVersion.WithKind(BadgeKind)
)

// Label type metadata
var (
	LabelKind             = reflect.TypeOf(Label{}).Name()
	LabelGroupKind        = schema.GroupKind{Group: Group, Kind: LabelKind}.String()
	LabelKindAPIVersion   = LabelKind + "." + SchemeGroupVersion.String()
	LabelGroupVersionKind = SchemeGroupVersion.WithKind(LabelKind)
)

// IntegrationMattermost type metadata
var (
	IntegrationMattermostKind             = reflect.TypeOf(IntegrationMattermost{}).Name()
	IntegrationMattermostGroupKind        = schema.GroupKind{Group: Group, Kind: IntegrationMattermostKind}.String()
	IntegrationMattermostKindAPIVersion   = IntegrationMattermostKind + "." + SchemeGroupVersion.String()
	IntegrationMattermostGroupVersionKind = SchemeGroupVersion.WithKind(IntegrationMattermostKind)
)

// IntegrationHarbor type metadata
var (
	IntegrationHarborKind             = reflect.TypeOf(IntegrationHarbor{}).Name()
	IntegrationHarborGroupKind        = schema.GroupKind{Group: Group, Kind: IntegrationHarborKind}.String()
	IntegrationHarborKindAPIVersion   = IntegrationHarborKind + "." + SchemeGroupVersion.String()
	IntegrationHarborGroupVersionKind = SchemeGroupVersion.WithKind(IntegrationHarborKind)
)

// ProjectShareGroup type metadata
var (
	ProjectShareGroupKind             = reflect.TypeOf(ProjectShareGroup{}).Name()
	ProjectShareGroupGroupKind        = schema.GroupKind{Group: Group, Kind: ProjectShareGroupKind}.String()
	ProjectShareGroupKindAPIVersion   = ProjectShareGroupKind + "." + SchemeGroupVersion.String()
	ProjectShareGroupGroupVersionKind = SchemeGroupVersion.WithKind(ProjectShareGroupKind)
)

// ServiceAccount type metadata
var (
	ServiceAccountKind             = reflect.TypeOf(ServiceAccount{}).Name()
	ServiceAccountGroupKind        = schema.GroupKind{Group: Group, Kind: ServiceAccountKind}.String()
	ServiceAccountKindAPIVersion   = ServiceAccountKind + "." + SchemeGroupVersion.String()
	ServiceAccountGroupVersionKind = SchemeGroupVersion.WithKind(ServiceAccountKind)
)

// ServiceAccountAccessToken type metadata
var (
	ServiceAccountAccessTokenKind             = reflect.TypeOf(ServiceAccountAccessToken{}).Name()
	ServiceAccountAccessTokenGroupKind        = schema.GroupKind{Group: Group, Kind: ServiceAccountAccessTokenKind}.String()
	ServiceAccountAccessTokenKindAPIVersion   = ServiceAccountAccessTokenKind + "." + SchemeGroupVersion.String()
	ServiceAccountAccessTokenGroupVersionKind = SchemeGroupVersion.WithKind(ServiceAccountAccessTokenKind)
)

func init() {
	SchemeBuilder.Register(&Project{}, &ProjectList{})
	SchemeBuilder.Register(&Hook{}, &HookList{})
	SchemeBuilder.Register(&Member{}, &MemberList{})
	SchemeBuilder.Register(&ApprovalRule{}, &ApprovalRuleList{})
	SchemeBuilder.Register(&DeployToken{}, &DeployTokenList{})
	SchemeBuilder.Register(&Variable{}, &VariableList{})
	SchemeBuilder.Register(&RepositoryFile{}, &RepositoryFileList{})
	SchemeBuilder.Register(&DeployKey{}, &DeployKeyList{})
	SchemeBuilder.Register(&AccessToken{}, &AccessTokenList{})
	SchemeBuilder.Register(&PipelineSchedule{}, &PipelineScheduleList{})
	SchemeBuilder.Register(&Runner{}, &RunnerList{})
	SchemeBuilder.Register(&ProtectedBranch{}, &ProtectedBranchList{})
	SchemeBuilder.Register(&ProtectedTag{}, &ProtectedTagList{})
	SchemeBuilder.Register(&ProtectedEnvironment{}, &ProtectedEnvironmentList{})
	SchemeBuilder.Register(&Badge{}, &BadgeList{})

	// Mattermost
	SchemeBuilder.Register(&IntegrationMattermost{}, &IntegrationMattermostList{})
	SchemeBuilder.Register(&IntegrationEmailsOnPush{}, &IntegrationEmailsOnPushList{})
	// Harbor
	SchemeBuilder.Register(&IntegrationHarbor{}, &IntegrationHarborList{})
	SchemeBuilder.Register(&IntegrationJenkins{}, &IntegrationJenkinsList{})
	SchemeBuilder.Register(&IntegrationMicrosoftTeams{}, &IntegrationMicrosoftTeamsList{})
	SchemeBuilder.Register(&IntegrationTelegram{}, &IntegrationTelegramList{})
	SchemeBuilder.Register(&IntegrationPipelinesEmail{}, &IntegrationPipelinesEmailList{})
	SchemeBuilder.Register(&IntegrationGithub{}, &IntegrationGithubList{})
	SchemeBuilder.Register(&ProjectShareGroup{}, &ProjectShareGroupList{})
	SchemeBuilder.Register(&ServiceAccount{}, &ServiceAccountList{})
	SchemeBuilder.Register(&ServiceAccountAccessToken{}, &ServiceAccountAccessTokenList{})
	SchemeBuilder.Register(&IntegrationCustomIssueTracker{}, &IntegrationCustomIssueTrackerList{})
	SchemeBuilder.Register(&IntegrationExternalWiki{}, &IntegrationExternalWikiList{})
	SchemeBuilder.Register(&IntegrationRedmine{}, &IntegrationRedmineList{})
	SchemeBuilder.Register(&IntegrationYouTrack{}, &IntegrationYouTrackList{})
	SchemeBuilder.Register(&Label{}, &LabelList{})
}
