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
	"context"
	"strconv"

	"github.com/crossplane/crossplane-runtime/v2/pkg/reference"
	"github.com/pkg/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/crossplane-contrib/provider-gitlab/apis/namespaced/groups/v1alpha1"
)

// resolve int64 ptr to string value
func fromPtrValue(v *int64) string {
	if v == nil {
		return ""
	}
	return strconv.FormatInt(*v, 10)
}

// resolve string value to int64 pointer
func toPtrValue(v string) (*int64, error) {
	if v == "" {
		return nil, nil
	}

	r, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return nil, err
	}

	return &r, nil
}

// ResolveReferences of this Hook
func (mg *Hook) ResolveReferences(ctx context.Context, c client.Reader) error {
	r := reference.NewAPINamespacedResolver(c, mg)

	// resolve spec.forProvider.projectIdRef
	rsp, err := r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.ProjectID),
		Reference:    mg.Spec.ForProvider.ProjectIDRef,
		Selector:     mg.Spec.ForProvider.ProjectIDSelector,
		To:           reference.To{Managed: &Project{}, List: &ProjectList{}},
		Extract:      ProjectID(),
	})

	if err != nil {
		return errors.Wrap(err, "spec.forProvider.projectId")
	}

	resolvedID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider")
	}

	mg.Spec.ForProvider.ProjectID = resolvedID
	mg.Spec.ForProvider.ProjectIDRef = rsp.ResolvedReference

	return nil
}

// ResolveReferences of this Hook
func (mg *ApprovalRule) ResolveReferences(ctx context.Context, c client.Reader) error {
	r := reference.NewAPINamespacedResolver(c, mg)

	// resolve spec.forProvider.projectIdRef
	rsp, err := r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.ProjectID),
		Reference:    mg.Spec.ForProvider.ProjectIDRef,
		Selector:     mg.Spec.ForProvider.ProjectIDSelector,
		To:           reference.To{Managed: &Project{}, List: &ProjectList{}},
		Extract:      ProjectID(),
	})

	if err != nil {
		return errors.Wrap(err, "spec.forProvider.projectId")
	}

	resolvedID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider")
	}

	mg.Spec.ForProvider.ProjectID = resolvedID
	mg.Spec.ForProvider.ProjectIDRef = rsp.ResolvedReference

	return nil
}

// ResolveReferences of this Project
func (mg *Project) ResolveReferences(ctx context.Context, c client.Reader) error {
	r := reference.NewAPINamespacedResolver(c, mg)

	// resolve spec.forProvider.namespaceIdRef
	rsp, err := r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.NamespaceID),
		Reference:    mg.Spec.ForProvider.NamespaceIDRef,
		Selector:     mg.Spec.ForProvider.NamespaceIDSelector,
		To:           reference.To{Managed: &v1alpha1.Group{}, List: &v1alpha1.GroupList{}},
		Extract:      v1alpha1.GroupID(),
	})

	if err != nil {
		return errors.Wrap(err, "spec.forProvider.namespaceId")
	}

	resolvedID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider")
	}

	mg.Spec.ForProvider.NamespaceID = resolvedID
	mg.Spec.ForProvider.NamespaceIDRef = rsp.ResolvedReference

	return nil
}

// ResolveReferences of this Deploy Token
func (mg *DeployToken) ResolveReferences(ctx context.Context, c client.Reader) error {
	r := reference.NewAPINamespacedResolver(c, mg)

	// resolve spec.forProvider.projectIdRef
	rsp, err := r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.ProjectID),
		Reference:    mg.Spec.ForProvider.ProjectIDRef,
		Selector:     mg.Spec.ForProvider.ProjectIDSelector,
		To:           reference.To{Managed: &Project{}, List: &ProjectList{}},
		Extract:      ProjectID(),
	})

	if err != nil {
		return errors.Wrap(err, "spec.forProvider.projectId")
	}

	resolvedID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider")
	}

	mg.Spec.ForProvider.ProjectID = resolvedID
	mg.Spec.ForProvider.ProjectIDRef = rsp.ResolvedReference

	return nil
}

// ResolveReferences of this Project Member
func (mg *Member) ResolveReferences(ctx context.Context, c client.Reader) error {
	r := reference.NewAPINamespacedResolver(c, mg)

	// resolve spec.forProvider.projectIdRef
	rsp, err := r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.ProjectID),
		Reference:    mg.Spec.ForProvider.ProjectIDRef,
		Selector:     mg.Spec.ForProvider.ProjectIDSelector,
		To:           reference.To{Managed: &Project{}, List: &ProjectList{}},
		Extract:      ProjectID(),
	})

	if err != nil {
		return errors.Wrap(err, "spec.forProvider.projectId")
	}

	resolvedID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider")
	}

	mg.Spec.ForProvider.ProjectID = resolvedID
	mg.Spec.ForProvider.ProjectIDRef = rsp.ResolvedReference

	return nil
}

// ResolveReferences of this Variable
func (mg *Variable) ResolveReferences(ctx context.Context, c client.Reader) error {
	r := reference.NewAPINamespacedResolver(c, mg)

	// resolve spec.forProvider.projectIdRef
	rsp, err := r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.ProjectID),
		Reference:    mg.Spec.ForProvider.ProjectIDRef,
		Selector:     mg.Spec.ForProvider.ProjectIDSelector,
		To:           reference.To{Managed: &Project{}, List: &ProjectList{}},
		Extract:      ProjectID(),
	})

	if err != nil {
		return errors.Wrap(err, "spec.forProvider.projectId")
	}

	resolvedID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider")
	}

	mg.Spec.ForProvider.ProjectID = resolvedID
	mg.Spec.ForProvider.ProjectIDRef = rsp.ResolvedReference

	return nil
}

// ResolveReferences of this Runner
func (mg *Runner) ResolveReferences(ctx context.Context, c client.Reader) error {
	r := reference.NewAPINamespacedResolver(c, mg)

	// resolve spec.forProvider.projectIdRef
	rsp, err := r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.ProjectID),
		Reference:    mg.Spec.ForProvider.ProjectIDRef,
		Selector:     mg.Spec.ForProvider.ProjectIDSelector,
		To:           reference.To{Managed: &Project{}, List: &ProjectList{}},
		Extract:      ProjectID(),
	})

	if err != nil {
		return errors.Wrap(err, "spec.forProvider.projectId")
	}

	resolvedID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider")
	}

	mg.Spec.ForProvider.ProjectID = resolvedID
	mg.Spec.ForProvider.ProjectIDRef = rsp.ResolvedReference

	return nil
}

// ResolveReferences of this Badge
func (mg *Badge) ResolveReferences(ctx context.Context, c client.Reader) error {
	r := reference.NewAPINamespacedResolver(c, mg)

	// resolve spec.forProvider.projectIdRef
	rsp, err := r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.ProjectID),
		Reference:    mg.Spec.ForProvider.ProjectIDRef,
		Selector:     mg.Spec.ForProvider.ProjectIDSelector,
		To:           reference.To{Managed: &Project{}, List: &ProjectList{}},
		Extract:      ProjectID(),
	})

	if err != nil {
		return errors.Wrap(err, "spec.forProvider.projectId")
	}

	resolvedID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider")
	}

	mg.Spec.ForProvider.ProjectID = resolvedID
	mg.Spec.ForProvider.ProjectIDRef = rsp.ResolvedReference

	return nil
}

// ResolveReferences of this Label
func (mg *Label) ResolveReferences(ctx context.Context, c client.Reader) error {
	r := reference.NewAPINamespacedResolver(c, mg)

	// resolve spec.forProvider.projectIdRef
	rsp, err := r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.ProjectID),
		Reference:    mg.Spec.ForProvider.ProjectIDRef,
		Selector:     mg.Spec.ForProvider.ProjectIDSelector,
		To:           reference.To{Managed: &Project{}, List: &ProjectList{}},
		Extract:      ProjectID(),
	})

	if err != nil {
		return errors.Wrap(err, "spec.forProvider.projectId")
	}

	resolvedID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider.projectId")
	}

	mg.Spec.ForProvider.ProjectID = resolvedID
	mg.Spec.ForProvider.ProjectIDRef = rsp.ResolvedReference

	return nil
}

// ResolveReferences of this IntegrationMattermost
func (mg *IntegrationMattermost) ResolveReferences(ctx context.Context, c client.Reader) error {
	r := reference.NewAPINamespacedResolver(c, mg)

	// resolve spec.forProvider.projectIdRef
	rsp, err := r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.ProjectID),
		Reference:    mg.Spec.ForProvider.ProjectIDRef,
		Selector:     mg.Spec.ForProvider.ProjectIDSelector,
		To:           reference.To{Managed: &Project{}, List: &ProjectList{}},
		Extract:      ProjectID(),
	})

	if err != nil {
		return errors.Wrap(err, "spec.forProvider.projectId")
	}

	resolvedID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider")
	}
	mg.Spec.ForProvider.ProjectID = resolvedID
	mg.Spec.ForProvider.ProjectIDRef = rsp.ResolvedReference

	return nil
}

// ResolveReferences of this IntegrationHarbor
func (mg *IntegrationHarbor) ResolveReferences(ctx context.Context, c client.Reader) error {
	r := reference.NewAPINamespacedResolver(c, mg)

	// resolve spec.forProvider.projectIdRef
	rsp, err := r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.ProjectID),
		Reference:    mg.Spec.ForProvider.ProjectIDRef,
		Selector:     mg.Spec.ForProvider.ProjectIDSelector,
		To:           reference.To{Managed: &Project{}, List: &ProjectList{}},
		Extract:      ProjectID(),
	})

	if err != nil {
		return errors.Wrap(err, "spec.forProvider.projectId")
	}

	resolvedID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider.projectId")
	}

	mg.Spec.ForProvider.ProjectID = resolvedID
	mg.Spec.ForProvider.ProjectIDRef = rsp.ResolvedReference

	return nil
}

// ResolveReferences of this ServiceAccount
func (mg *ServiceAccount) ResolveReferences(ctx context.Context, c client.Reader) error {
	r := reference.NewAPINamespacedResolver(c, mg)

	// resolve spec.forProvider.projectIdRef
	rsp, err := r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.ProjectID),
		Reference:    mg.Spec.ForProvider.ProjectIDRef,
		Selector:     mg.Spec.ForProvider.ProjectIDSelector,
		To:           reference.To{Managed: &Project{}, List: &ProjectList{}},
		Extract:      ProjectID(),
	})

	if err != nil {
		return errors.Wrap(err, "spec.forProvider.projectId")
	}

	resolvedID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider.projectId")
	}

	mg.Spec.ForProvider.ProjectID = resolvedID
	mg.Spec.ForProvider.ProjectIDRef = rsp.ResolvedReference

	return nil
}

// ResolveReferences of this ServiceAccountAccessToken
func (mg *ServiceAccountAccessToken) ResolveReferences(ctx context.Context, c client.Reader) error {
	r := reference.NewAPINamespacedResolver(c, mg)

	// resolve spec.forProvider.projectIdRef
	rsp, err := r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.ProjectID),
		Reference:    mg.Spec.ForProvider.ProjectIDRef,
		Selector:     mg.Spec.ForProvider.ProjectIDSelector,
		To:           reference.To{Managed: &Project{}, List: &ProjectList{}},
		Extract:      ProjectID(),
	})

	if err != nil {
		return errors.Wrap(err, "spec.forProvider.projectId")
	}

	resolvedID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider.projectId")
	}

	mg.Spec.ForProvider.ProjectID = resolvedID
	mg.Spec.ForProvider.ProjectIDRef = rsp.ResolvedReference

	// resolve spec.forProvider.serviceAccountIdRef
	rsp, err = r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.ServiceAccountID),
		Reference:    mg.Spec.ForProvider.ServiceAccountIDRef,
		Selector:     mg.Spec.ForProvider.ServiceAccountIDSelector,
		To:           reference.To{Managed: &ServiceAccount{}, List: &ServiceAccountList{}},
		Extract:      reference.ExternalName(),
	})

	if err != nil {
		return errors.Wrap(err, "spec.forProvider.serviceAccountId")
	}

	resolvedSAID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider.serviceAccountId")
	}

	mg.Spec.ForProvider.ServiceAccountID = resolvedSAID
	mg.Spec.ForProvider.ServiceAccountIDRef = rsp.ResolvedReference

	return nil
}
