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

package groups

import (
	"encoding/json"
	"testing"

	"github.com/google/go-cmp/cmp"
	gitlab "gitlab.com/gitlab-org/api/client-go/v3"

	"github.com/crossplane-contrib/provider-gitlab/apis/namespaced/groups/v1alpha1"
)

func TestGenerateGroupLabelOptions(t *testing.T) {
	cases := map[string]struct {
		params     v1alpha1.LabelParameters
		wantCreate string
		wantUpdate string
	}{
		"AllFields": {
			params: v1alpha1.LabelParameters{
				Name:        "workflow::in review",
				Color:       "#428BCA",
				Description: new("Waiting for review"),
				Priority:    new(int64(10)),
				Archived:    new(false),
			},
			wantCreate: `{"name":"workflow::in review","color":"#428BCA","description":"Waiting for review","priority":10,"archived":false}`,
			wantUpdate: `{"new_name":"workflow::in review","color":"#428BCA","description":"Waiting for review","priority":10,"archived":false}`,
		},
		"OnlyRequiredFields": {
			params:     v1alpha1.LabelParameters{Name: "bug", Color: "red"},
			wantCreate: `{"name":"bug","color":"red"}`,
			wantUpdate: `{"new_name":"bug","color":"red"}`,
		},
		"PriorityZero": {
			params:     v1alpha1.LabelParameters{Name: "bug", Color: "red", Priority: new(int64(0))},
			wantCreate: `{"name":"bug","color":"red","priority":0}`,
			wantUpdate: `{"new_name":"bug","color":"red","priority":0}`,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			create, err := json.Marshal(GenerateCreateGroupLabelOptions(&tc.params))
			if err != nil {
				t.Fatalf("json.Marshal(create): %v", err)
			}
			if diff := cmp.Diff(tc.wantCreate, string(create)); diff != "" {
				t.Errorf("GenerateCreateGroupLabelOptions(): -want, +got:\n%s", diff)
			}
			update, err := json.Marshal(GenerateUpdateGroupLabelOptions(&tc.params))
			if err != nil {
				t.Fatalf("json.Marshal(update): %v", err)
			}
			if diff := cmp.Diff(tc.wantUpdate, string(update)); diff != "" {
				t.Errorf("GenerateUpdateGroupLabelOptions(): -want, +got:\n%s", diff)
			}
		})
	}
}

func TestGenerateLabelObservation(t *testing.T) {
	cases := map[string]struct {
		label *gitlab.GroupLabel
		want  v1alpha1.LabelObservation
	}{
		"WithPriority": {
			label: &gitlab.GroupLabel{
				ID: 5, Name: "bug", Color: "#FF0000", TextColor: "#FFFFFF", Description: "d",
				Priority: gitlab.NewNullableWithValue(int64(3)), Archived: true, Subscribed: true,
				OpenIssuesCount: 1, ClosedIssuesCount: 2, OpenMergeRequestsCount: 3,
			},
			want: v1alpha1.LabelObservation{
				ID: 5, Name: "bug", Color: "#FF0000", TextColor: "#FFFFFF", Description: "d",
				Priority: new(int64(3)), Archived: true, Subscribed: true,
				OpenIssuesCount: 1, ClosedIssuesCount: 2, OpenMergeRequestsCount: 3,
			},
		},
		"NullPriority": {
			label: &gitlab.GroupLabel{ID: 5, Name: "bug", Priority: gitlab.NewNullNullable[int64]()},
			want:  v1alpha1.LabelObservation{ID: 5, Name: "bug"},
		},
		"UnspecifiedPriority": {
			label: &gitlab.GroupLabel{ID: 5, Name: "bug"},
			want:  v1alpha1.LabelObservation{ID: 5, Name: "bug"},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if diff := cmp.Diff(tc.want, GenerateLabelObservation(tc.label)); diff != "" {
				t.Errorf("GenerateLabelObservation(): -want, +got:\n%s", diff)
			}
		})
	}
}

func TestIsLabelUpToDate(t *testing.T) {
	observed := func(m ...func(*gitlab.GroupLabel)) *gitlab.GroupLabel {
		l := &gitlab.GroupLabel{
			Name:        "workflow::in review",
			Color:       "#428BCA",
			Description: "Waiting for review",
			Priority:    gitlab.NewNullableWithValue(int64(10)),
			Archived:    false,
		}
		for _, f := range m {
			f(l)
		}
		return l
	}
	spec := func(m ...func(*v1alpha1.LabelParameters)) *v1alpha1.LabelParameters {
		p := &v1alpha1.LabelParameters{
			Name:        "workflow::in review",
			Color:       "#428BCA",
			Description: new("Waiting for review"),
			Priority:    new(int64(10)),
			Archived:    new(false),
		}
		for _, f := range m {
			f(p)
		}
		return p
	}

	cases := map[string]struct {
		spec     *v1alpha1.LabelParameters
		observed *gitlab.GroupLabel
		want     bool
	}{
		"NilSpec":           {spec: nil, observed: observed(), want: true},
		"NilObserved":       {spec: spec(), observed: nil, want: false},
		"Same":              {spec: spec(), observed: observed(), want: true},
		"NameDiffers":       {spec: spec(func(p *v1alpha1.LabelParameters) { p.Name = "workflow::done" }), observed: observed(), want: false},
		"ColorCaseDiffers":  {spec: spec(func(p *v1alpha1.LabelParameters) { p.Color = "#428bca" }), observed: observed(), want: true},
		"ColorName":         {spec: spec(func(p *v1alpha1.LabelParameters) { p.Color = "red" }), observed: observed(func(l *gitlab.GroupLabel) { l.Color = "#FF0000" }), want: true},
		"ColorDiffers":      {spec: spec(func(p *v1alpha1.LabelParameters) { p.Color = "#FF0000" }), observed: observed(), want: false},
		"DescriptionUnset":  {spec: spec(func(p *v1alpha1.LabelParameters) { p.Description = nil }), observed: observed(), want: true},
		"DescriptionDiffer": {spec: spec(func(p *v1alpha1.LabelParameters) { p.Description = new("other") }), observed: observed(), want: false},
		"PriorityUnset":     {spec: spec(func(p *v1alpha1.LabelParameters) { p.Priority = nil }), observed: observed(), want: true},
		"PriorityUnsetObservedNull": {
			spec:     spec(func(p *v1alpha1.LabelParameters) { p.Priority = nil }),
			observed: observed(func(l *gitlab.GroupLabel) { l.Priority = gitlab.NewNullNullable[int64]() }),
			want:     true,
		},
		"PrioritySetObservedNull": {
			spec:     spec(),
			observed: observed(func(l *gitlab.GroupLabel) { l.Priority = gitlab.NewNullNullable[int64]() }),
			want:     false,
		},
		"PriorityDiffers": {spec: spec(func(p *v1alpha1.LabelParameters) { p.Priority = new(int64(1)) }), observed: observed(), want: false},
		"ArchivedUnset":   {spec: spec(func(p *v1alpha1.LabelParameters) { p.Archived = nil }), observed: observed(func(l *gitlab.GroupLabel) { l.Archived = true }), want: true},
		"ArchivedDiffers": {spec: spec(), observed: observed(func(l *gitlab.GroupLabel) { l.Archived = true }), want: false},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := IsLabelUpToDate(tc.spec, tc.observed); got != tc.want {
				t.Errorf("IsLabelUpToDate() = %v, want %v", got, tc.want)
			}
		})
	}
}
