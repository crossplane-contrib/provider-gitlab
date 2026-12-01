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

package projects

import (
	gitlab "gitlab.com/gitlab-org/api/client-go/v3"

	"github.com/crossplane-contrib/provider-gitlab/apis/namespaced/projects/v1alpha1"
	"github.com/crossplane-contrib/provider-gitlab/pkg/common"
	"github.com/crossplane-contrib/provider-gitlab/pkg/namespaced/clients"
)

// LabelClient defines the Gitlab project label operations the Label controller uses.
type LabelClient interface {
	GetLabel(pid any, lid any, options ...gitlab.RequestOptionFunc) (*gitlab.Label, *gitlab.Response, error)
	CreateLabel(pid any, opt *gitlab.CreateLabelOptions, options ...gitlab.RequestOptionFunc) (*gitlab.Label, *gitlab.Response, error)
	UpdateLabel(pid any, lid any, opt *gitlab.UpdateLabelOptions, options ...gitlab.RequestOptionFunc) (*gitlab.Label, *gitlab.Response, error)
	DeleteLabel(pid any, lid any, opt *gitlab.DeleteLabelOptions, options ...gitlab.RequestOptionFunc) (*gitlab.Response, error)
}

// NewLabelClient returns a new Gitlab Labels service
func NewLabelClient(cfg common.Config) LabelClient {
	git := common.NewClient(cfg)
	return git.Labels
}

// labelPriority returns the priority to send. An unset priority is left out
// of the request so GitLab keeps its current value.
func labelPriority(p *int64) gitlab.Nullable[int64] {
	if p == nil {
		return nil
	}
	return gitlab.NewNullableWithValue(*p)
}

// GenerateCreateLabelOptions generates project label creation options from v1alpha1 parameters
func GenerateCreateLabelOptions(p *v1alpha1.LabelParameters) *gitlab.CreateLabelOptions {
	return &gitlab.CreateLabelOptions{
		Name:        &p.Name,
		Color:       &p.Color,
		Description: p.Description,
		Priority:    labelPriority(p.Priority),
		Archived:    p.Archived,
	}
}

// GenerateUpdateLabelOptions generates project label update options from
// v1alpha1 parameters. The label is addressed by ID, so Name carries the
// desired name as NewName to rename it.
func GenerateUpdateLabelOptions(p *v1alpha1.LabelParameters) *gitlab.UpdateLabelOptions {
	return &gitlab.UpdateLabelOptions{
		NewName:     &p.Name,
		Color:       &p.Color,
		Description: p.Description,
		Priority:    labelPriority(p.Priority),
		Archived:    p.Archived,
	}
}

// observedLabelPriority returns the label priority, or nil if GitLab reports none.
func observedLabelPriority(l *gitlab.Label) *int64 {
	v, err := l.Priority.Get()
	if err != nil {
		return nil
	}
	return &v
}

// GenerateLabelObservation generates v1alpha1 observation from Gitlab Label
func GenerateLabelObservation(l *gitlab.Label) v1alpha1.LabelObservation {
	return v1alpha1.LabelObservation{
		ID:                     l.ID,
		Name:                   l.Name,
		Color:                  l.Color,
		TextColor:              l.TextColor,
		Description:            l.Description,
		Priority:               observedLabelPriority(l),
		Archived:               l.Archived,
		IsProjectLabel:         l.IsProjectLabel,
		Subscribed:             l.Subscribed,
		OpenIssuesCount:        l.OpenIssuesCount,
		ClosedIssuesCount:      l.ClosedIssuesCount,
		OpenMergeRequestsCount: l.OpenMergeRequestsCount,
	}
}

// IsLabelUpToDate checks whether the observed Gitlab Label is up to date
// compared to the desired v1alpha1 parameters
func IsLabelUpToDate(spec *v1alpha1.LabelParameters, observed *gitlab.Label) bool {
	if spec == nil {
		return true
	}
	if observed == nil {
		return false
	}

	return spec.Name == observed.Name &&
		common.IsLabelColorEqual(spec.Color, observed.Color) &&
		clients.IsComparableEqualToComparablePtr(spec.Description, observed.Description) &&
		clients.IsComparablePtrEqualToComparablePtr(spec.Priority, observedLabelPriority(observed)) &&
		clients.IsComparableEqualToComparablePtr(spec.Archived, observed.Archived)
}
