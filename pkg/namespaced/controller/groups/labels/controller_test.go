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

package labels

import (
	"context"
	"net/http"
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	"github.com/crossplane/crossplane-runtime/v2/pkg/test"
	v2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/google/go-cmp/cmp"
	"github.com/pkg/errors"
	gitlab "gitlab.com/gitlab-org/api/client-go/v3"

	"github.com/crossplane-contrib/provider-gitlab/apis/namespaced/groups/v1alpha1"
	"github.com/crossplane-contrib/provider-gitlab/pkg/namespaced/clients/groups"
)

var (
	unexpectedItem resource.Managed
	errBoom        = errors.New("boom")
	groupID        = int64(1234)
)

var _ groups.LabelClient = &mockLabelClient{}

type mockLabelClient struct {
	GetFn    func(gid any, lid any) (*gitlab.GroupLabel, *gitlab.Response, error)
	CreateFn func(gid any, opt *gitlab.CreateGroupLabelOptions) (*gitlab.GroupLabel, *gitlab.Response, error)
	UpdateFn func(gid any, lid any, opt *gitlab.UpdateGroupLabelOptions) (*gitlab.GroupLabel, *gitlab.Response, error)
	DeleteFn func(gid any, lid any) (*gitlab.Response, error)
}

func (m *mockLabelClient) GetGroupLabel(gid any, lid any, _ ...gitlab.RequestOptionFunc) (*gitlab.GroupLabel, *gitlab.Response, error) {
	return m.GetFn(gid, lid)
}

func (m *mockLabelClient) CreateGroupLabel(gid any, opt *gitlab.CreateGroupLabelOptions, _ ...gitlab.RequestOptionFunc) (*gitlab.GroupLabel, *gitlab.Response, error) {
	return m.CreateFn(gid, opt)
}

func (m *mockLabelClient) UpdateGroupLabel(gid any, lid any, opt *gitlab.UpdateGroupLabelOptions, _ ...gitlab.RequestOptionFunc) (*gitlab.GroupLabel, *gitlab.Response, error) {
	return m.UpdateFn(gid, lid, opt)
}

func (m *mockLabelClient) DeleteGroupLabel(gid any, lid any, _ *gitlab.DeleteGroupLabelOptions, _ ...gitlab.RequestOptionFunc) (*gitlab.Response, error) {
	return m.DeleteFn(gid, lid)
}

func okResponse() *gitlab.Response {
	return &gitlab.Response{Response: &http.Response{StatusCode: http.StatusOK}}
}

func notFoundResponse() *gitlab.Response {
	return &gitlab.Response{Response: &http.Response{StatusCode: http.StatusNotFound, Header: http.Header{"Content-Type": {"application/json"}}}}
}

type labelModifier func(*v1alpha1.Label)

func withGroupID() labelModifier {
	return func(r *v1alpha1.Label) { r.Spec.ForProvider.GroupID = &groupID }
}

func withExternalName(n string) labelModifier {
	return func(r *v1alpha1.Label) { meta.SetExternalName(r, n) }
}

func withParams(f func(*v1alpha1.LabelParameters)) labelModifier {
	return func(r *v1alpha1.Label) { f(&r.Spec.ForProvider) }
}

func withConditions(c ...v2.Condition) labelModifier {
	return func(r *v1alpha1.Label) { r.Status.Conditions = c }
}

func withObservation(o v1alpha1.LabelObservation) labelModifier {
	return func(r *v1alpha1.Label) { r.Status.AtProvider = o }
}

func label(m ...labelModifier) *v1alpha1.Label {
	cr := &v1alpha1.Label{}
	cr.Spec.ForProvider.Name = "workflow::in review"
	cr.Spec.ForProvider.Color = "#428BCA"
	for _, f := range m {
		f(cr)
	}
	return cr
}

func gitlabLabel() *gitlab.GroupLabel {
	return &gitlab.GroupLabel{
		ID:          7,
		Name:        "workflow::in review",
		Color:       "#428bca",
		TextColor:   "#FFFFFF",
		Description: "Waiting for review",
		Priority:    gitlab.NewNullableWithValue(int64(10)),
	}
}

func TestConnect(t *testing.T) {
	cases := map[string]struct {
		cr  resource.Managed
		err error
	}{
		"InvalidInput":           {cr: unexpectedItem, err: errors.New(errNotLabel)},
		"ProviderConfigRefUnset": {cr: label(), err: errors.New("providerConfigRef is not given")},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			c := &connector{}
			_, err := c.Connect(context.Background(), tc.cr)
			if diff := cmp.Diff(tc.err, err, test.EquateErrors()); diff != "" {
				t.Errorf("Connect(): -want error, +got error:\n%s", diff)
			}
		})
	}
}

func TestObserve(t *testing.T) {
	type want struct {
		cr     resource.Managed
		result managed.ExternalObservation
		err    error
	}

	cases := map[string]struct {
		client groups.LabelClient
		cr     resource.Managed
		want   want
	}{
		"InvalidInput": {
			cr:   unexpectedItem,
			want: want{cr: unexpectedItem, err: errors.New(errNotLabel)},
		},
		"MissingGroupID": {
			cr:   label(),
			want: want{cr: label(), err: errors.New(errGroupIDMissing)},
		},
		"NoExternalName": {
			cr:   label(withGroupID()),
			want: want{cr: label(withGroupID()), result: managed.ExternalObservation{ResourceExists: false}},
		},
		"InvalidExternalName": {
			cr:   label(withGroupID(), withExternalName("bug")),
			want: want{cr: label(withGroupID(), withExternalName("bug")), err: errors.New(errInvalidExternalID)},
		},
		"NotFound": {
			client: &mockLabelClient{GetFn: func(_, _ any) (*gitlab.GroupLabel, *gitlab.Response, error) {
				return nil, notFoundResponse(), errBoom
			}},
			cr:   label(withGroupID(), withExternalName("7")),
			want: want{cr: label(withGroupID(), withExternalName("7")), result: managed.ExternalObservation{ResourceExists: false}},
		},
		"GetFailed": {
			client: &mockLabelClient{GetFn: func(_, _ any) (*gitlab.GroupLabel, *gitlab.Response, error) {
				return nil, &gitlab.Response{Response: &http.Response{StatusCode: http.StatusInternalServerError}}, errBoom
			}},
			cr:   label(withGroupID(), withExternalName("7")),
			want: want{cr: label(withGroupID(), withExternalName("7")), err: errors.Wrap(errBoom, errGetFailed)},
		},
		"LateInitializesAndUpToDate": {
			client: &mockLabelClient{GetFn: func(gid, lid any) (*gitlab.GroupLabel, *gitlab.Response, error) {
				if gid != groupID || lid != int64(7) {
					return nil, nil, errors.Errorf("unexpected gid %v lid %v", gid, lid)
				}
				return gitlabLabel(), okResponse(), nil
			}},
			cr: label(withGroupID(), withExternalName("7")),
			want: want{
				cr: label(withGroupID(), withExternalName("7"),
					withParams(func(p *v1alpha1.LabelParameters) {
						p.Description = new("Waiting for review")
						p.Priority = new(int64(10))
						p.Archived = new(false)
					}),
					withConditions(v2.Available()),
					withObservation(v1alpha1.LabelObservation{
						ID: 7, Name: "workflow::in review", Color: "#428bca", TextColor: "#FFFFFF",
						Description: "Waiting for review", Priority: new(int64(10)),
					}),
				),
				result: managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true, ResourceLateInitialized: true},
			},
		},
		"NullPriorityStaysUnset": {
			client: &mockLabelClient{GetFn: func(_, _ any) (*gitlab.GroupLabel, *gitlab.Response, error) {
				l := gitlabLabel()
				l.Priority = gitlab.NewNullNullable[int64]()
				return l, okResponse(), nil
			}},
			cr: label(withGroupID(), withExternalName("7"), withParams(func(p *v1alpha1.LabelParameters) {
				p.Description = new("Waiting for review")
				p.Archived = new(false)
			})),
			want: want{
				cr: label(withGroupID(), withExternalName("7"),
					withParams(func(p *v1alpha1.LabelParameters) {
						p.Description = new("Waiting for review")
						p.Archived = new(false)
					}),
					withConditions(v2.Available()),
					withObservation(v1alpha1.LabelObservation{
						ID: 7, Name: "workflow::in review", Color: "#428bca", TextColor: "#FFFFFF",
						Description: "Waiting for review",
					}),
				),
				result: managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true},
			},
		},
		"Renamed": {
			client: &mockLabelClient{GetFn: func(_, _ any) (*gitlab.GroupLabel, *gitlab.Response, error) {
				return gitlabLabel(), okResponse(), nil
			}},
			cr: label(withGroupID(), withExternalName("7"), withParams(func(p *v1alpha1.LabelParameters) {
				p.Name = "workflow::done"
				p.Description = new("Waiting for review")
				p.Priority = new(int64(10))
				p.Archived = new(false)
			})),
			want: want{
				cr: label(withGroupID(), withExternalName("7"),
					withParams(func(p *v1alpha1.LabelParameters) {
						p.Name = "workflow::done"
						p.Description = new("Waiting for review")
						p.Priority = new(int64(10))
						p.Archived = new(false)
					}),
					withConditions(v2.Available()),
					withObservation(v1alpha1.LabelObservation{
						ID: 7, Name: "workflow::in review", Color: "#428bca", TextColor: "#FFFFFF",
						Description: "Waiting for review", Priority: new(int64(10)),
					}),
				),
				result: managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: false},
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			e := &external{client: tc.client}
			o, err := e.Observe(context.Background(), tc.cr)
			if diff := cmp.Diff(tc.want.err, err, test.EquateErrors()); diff != "" {
				t.Errorf("Observe(): -want error, +got error:\n%s", diff)
			}
			if diff := cmp.Diff(tc.want.cr, tc.cr, test.EquateConditions()); diff != "" {
				t.Errorf("Observe(): -want cr, +got cr:\n%s", diff)
			}
			if diff := cmp.Diff(tc.want.result, o); diff != "" {
				t.Errorf("Observe(): -want, +got:\n%s", diff)
			}
		})
	}
}

func TestCreate(t *testing.T) {
	type want struct {
		externalName string
		err          error
	}

	cases := map[string]struct {
		client groups.LabelClient
		cr     resource.Managed
		want   want
	}{
		"InvalidInput": {
			cr:   unexpectedItem,
			want: want{err: errors.New(errNotLabel)},
		},
		"MissingGroupID": {
			cr:   label(),
			want: want{err: errors.Wrap(errors.New(errGroupIDMissing), errCreateFailed)},
		},
		"Created": {
			client: &mockLabelClient{CreateFn: func(gid any, opt *gitlab.CreateGroupLabelOptions) (*gitlab.GroupLabel, *gitlab.Response, error) {
				if gid != groupID || *opt.Name != "workflow::in review" || *opt.Color != "#428BCA" {
					return nil, nil, errors.Errorf("unexpected create gid %v opt %v", gid, opt)
				}
				return &gitlab.GroupLabel{ID: 7}, okResponse(), nil
			}},
			cr:   label(withGroupID()),
			want: want{externalName: "7"},
		},
		"CreateFailed": {
			client: &mockLabelClient{CreateFn: func(_ any, _ *gitlab.CreateGroupLabelOptions) (*gitlab.GroupLabel, *gitlab.Response, error) {
				return nil, nil, errBoom
			}},
			cr:   label(withGroupID()),
			want: want{err: errors.Wrap(errBoom, errCreateFailed)},
		},
		"AdoptsExisting": {
			client: &mockLabelClient{GetFn: func(_, lid any) (*gitlab.GroupLabel, *gitlab.Response, error) {
				return &gitlab.GroupLabel{ID: 42}, okResponse(), nil
			}},
			cr:   label(withGroupID(), withParams(func(p *v1alpha1.LabelParameters) { p.ID = new(int64(42)) })),
			want: want{externalName: "42"},
		},
		"AdoptMissing": {
			client: &mockLabelClient{GetFn: func(_, _ any) (*gitlab.GroupLabel, *gitlab.Response, error) {
				return nil, notFoundResponse(), errBoom
			}},
			cr:   label(withGroupID(), withParams(func(p *v1alpha1.LabelParameters) { p.ID = new(int64(42)) })),
			want: want{err: errors.Wrap(errBoom, errAdoptFailed)},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			e := &external{client: tc.client}
			_, err := e.Create(context.Background(), tc.cr)
			if diff := cmp.Diff(tc.want.err, err, test.EquateErrors()); diff != "" {
				t.Errorf("Create(): -want error, +got error:\n%s", diff)
			}
			if tc.cr == nil {
				return
			}
			if diff := cmp.Diff(tc.want.externalName, meta.GetExternalName(tc.cr)); diff != "" {
				t.Errorf("Create(): -want external name, +got external name:\n%s", diff)
			}
		})
	}
}

func TestUpdate(t *testing.T) {
	cases := map[string]struct {
		client groups.LabelClient
		cr     resource.Managed
		err    error
	}{
		"InvalidInput":        {cr: unexpectedItem, err: errors.New(errNotLabel)},
		"MissingGroupID":      {cr: label(withExternalName("7")), err: errors.New(errGroupIDMissing)},
		"InvalidExternalName": {cr: label(withGroupID(), withExternalName("bug")), err: errors.New(errInvalidExternalID)},
		"RenamesByID": {
			client: &mockLabelClient{UpdateFn: func(gid, lid any, opt *gitlab.UpdateGroupLabelOptions) (*gitlab.GroupLabel, *gitlab.Response, error) {
				if gid != groupID || lid != int64(7) || opt.Name != nil || *opt.NewName != "workflow::done" {
					return nil, nil, errors.Errorf("unexpected update gid %v lid %v opt %v", gid, lid, opt)
				}
				return &gitlab.GroupLabel{}, okResponse(), nil
			}},
			cr: label(withGroupID(), withExternalName("7"), withParams(func(p *v1alpha1.LabelParameters) { p.Name = "workflow::done" })),
		},
		"UpdateFailed": {
			client: &mockLabelClient{UpdateFn: func(_, _ any, _ *gitlab.UpdateGroupLabelOptions) (*gitlab.GroupLabel, *gitlab.Response, error) {
				return nil, nil, errBoom
			}},
			cr:  label(withGroupID(), withExternalName("7")),
			err: errors.Wrap(errBoom, errUpdateFailed),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			e := &external{client: tc.client}
			_, err := e.Update(context.Background(), tc.cr)
			if diff := cmp.Diff(tc.err, err, test.EquateErrors()); diff != "" {
				t.Errorf("Update(): -want error, +got error:\n%s", diff)
			}
		})
	}
}

func TestDelete(t *testing.T) {
	cases := map[string]struct {
		client groups.LabelClient
		cr     resource.Managed
		err    error
	}{
		"InvalidInput":        {cr: unexpectedItem, err: errors.New(errNotLabel)},
		"MissingGroupID":      {cr: label(withExternalName("7")), err: errors.New(errGroupIDMissing)},
		"InvalidExternalName": {cr: label(withGroupID(), withExternalName("bug")), err: errors.New(errInvalidExternalID)},
		"Deleted": {
			client: &mockLabelClient{DeleteFn: func(gid, lid any) (*gitlab.Response, error) {
				if gid != groupID || lid != int64(7) {
					return nil, errors.Errorf("unexpected delete gid %v lid %v", gid, lid)
				}
				return &gitlab.Response{Response: &http.Response{StatusCode: http.StatusNoContent}}, nil
			}},
			cr: label(withGroupID(), withExternalName("7")),
		},
		"AlreadyGone": {
			client: &mockLabelClient{DeleteFn: func(_, _ any) (*gitlab.Response, error) {
				return notFoundResponse(), errBoom
			}},
			cr: label(withGroupID(), withExternalName("7")),
		},
		"DeleteFailed": {
			client: &mockLabelClient{DeleteFn: func(_, _ any) (*gitlab.Response, error) {
				return &gitlab.Response{Response: &http.Response{StatusCode: http.StatusInternalServerError}}, errBoom
			}},
			cr:  label(withGroupID(), withExternalName("7")),
			err: errors.Wrap(errBoom, errDeleteFailed),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			e := &external{client: tc.client}
			_, err := e.Delete(context.Background(), tc.cr)
			if diff := cmp.Diff(tc.err, err, test.EquateErrors()); diff != "" {
				t.Errorf("Delete(): -want error, +got error:\n%s", diff)
			}
		})
	}
}
