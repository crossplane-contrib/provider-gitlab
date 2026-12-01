/*
Copyright 2026 The Crossplane Authors.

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
	v2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// LabelParameters define the desired state of a Gitlab project label
// https://docs.gitlab.com/api/labels/
type LabelParameters struct {
	// ProjectID is the ID of the project to create the label in.
	// +optional
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="projectId is immutable"
	ProjectID *int64 `json:"projectId,omitempty"`

	// ProjectIDRef is a reference to a project to retrieve its projectId
	// +optional
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="projectIdRef is immutable"
	ProjectIDRef *v2.NamespacedReference `json:"projectIdRef,omitempty"`

	// ProjectIDSelector selects reference to a project to retrieve its projectId.
	// +optional
	ProjectIDSelector *v2.NamespacedSelector `json:"projectIdSelector,omitempty"`

	// ID is the ID of an existing label to import and manage.
	// If set, the controller will adopt the existing label instead of creating a new one.
	// If the label with this ID does not exist, resource creation will fail.
	// +optional
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="id is immutable"
	ID *int64 `json:"id,omitempty"`

	// Name of the label. Scoped labels use the "scope::value" form.
	// Quote the value in YAML if it contains ": " or starts with a special character.
	// Changing it renames the label.
	// +required
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`

	// Color of the label as "#RRGGBB" hex or a CSS color name.
	// Quote hex values in YAML, an unquoted "#" starts a comment.
	// +required
	// +kubebuilder:validation:MinLength=1
	Color string `json:"color"`

	// Description of the label.
	// +optional
	Description *string `json:"description,omitempty"`

	// Priority of the label. Must be greater than or equal to zero.
	// Left unset, the priority is taken from GitLab and not managed.
	// +optional
	// +kubebuilder:validation:Minimum=0
	Priority *int64 `json:"priority,omitempty"`

	// Archived marks the label as archived.
	// +optional
	Archived *bool `json:"archived,omitempty"`
}

// LabelObservation represents a project label.
//
// GitLab API docs:
// https://docs.gitlab.com/api/labels/
type LabelObservation struct {
	// ID of the label.
	ID int64 `json:"id,omitempty"`
	// Name of the label.
	Name string `json:"name,omitempty"`
	// Color of the label.
	Color string `json:"color,omitempty"`
	// TextColor is the text color GitLab picks for the label background.
	TextColor string `json:"textColor,omitempty"`
	// Description of the label.
	Description string `json:"description,omitempty"`
	// Priority of the label. Unset if the label has no priority.
	Priority *int64 `json:"priority,omitempty"`
	// Archived reports whether the label is archived.
	Archived bool `json:"archived,omitempty"`
	// IsProjectLabel reports whether the label belongs to a project.
	IsProjectLabel bool `json:"isProjectLabel,omitempty"`
	// Subscribed reports whether the provider's user is subscribed to the label.
	Subscribed bool `json:"subscribed,omitempty"`
	// OpenIssuesCount is the number of open issues with the label.
	OpenIssuesCount int64 `json:"openIssuesCount,omitempty"`
	// ClosedIssuesCount is the number of closed issues with the label.
	ClosedIssuesCount int64 `json:"closedIssuesCount,omitempty"`
	// OpenMergeRequestsCount is the number of open merge requests with the label.
	OpenMergeRequestsCount int64 `json:"openMergeRequestsCount,omitempty"`
}

// A LabelSpec defines the desired state of a Gitlab Project Label.
type LabelSpec struct {
	v2.ManagedResourceSpec `json:",inline"`
	ForProvider            LabelParameters `json:"forProvider"`
}

// A LabelStatus represents the observed state of a Gitlab Project Label.
type LabelStatus struct {
	v2.ManagedResourceStatus `json:",inline"`
	AtProvider               LabelObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true

// A Label is a managed resource that represents a Gitlab project label
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced,categories={crossplane,managed,gitlab}
type Label struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   LabelSpec   `json:"spec"`
	Status LabelStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// LabelList contains a list of Label items
type LabelList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Label `json:"items"`
}
