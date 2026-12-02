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
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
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

// ResolveReferences of this Variable
func (mg *Variable) ResolveReferences(ctx context.Context, c client.Reader) error {
	r := reference.NewAPINamespacedResolver(c, mg)

	// resolve spec.forProvider.projectIdRef
	rsp, err := r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.GroupID),
		Reference:    mg.Spec.ForProvider.GroupIDRef,
		Selector:     mg.Spec.ForProvider.GroupIDSelector,
		To:           reference.To{Managed: &Group{}, List: &GroupList{}},
		Extract:      GroupID(),
	})

	if err != nil {
		return errors.Wrap(err, "spec.forProvider.groupId")
	}

	resolvedID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider.groupId")
	}

	mg.Spec.ForProvider.GroupID = resolvedID
	mg.Spec.ForProvider.GroupIDRef = rsp.ResolvedReference

	return nil
}

// ResolveReferences of this Hook
func (mg *Hook) ResolveReferences(ctx context.Context, c client.Reader) error {
	r := reference.NewAPINamespacedResolver(c, mg)

	// resolve spec.forProvider.groupIdRef
	rsp, err := r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.GroupID),
		Reference:    mg.Spec.ForProvider.GroupIDRef,
		Selector:     mg.Spec.ForProvider.GroupIDSelector,
		To:           reference.To{Managed: &Group{}, List: &GroupList{}},
		Extract:      GroupID(),
	})

	if err != nil {
		return errors.Wrap(err, "spec.forProvider.groupId")
	}

	resolvedID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider.groupId")
	}

	mg.Spec.ForProvider.GroupID = resolvedID
	mg.Spec.ForProvider.GroupIDRef = rsp.ResolvedReference

	return nil
}

// ResolveReferences of this Member
func (mg *Member) ResolveReferences(ctx context.Context, c client.Reader) error {
	r := reference.NewAPINamespacedResolver(c, mg)

	// resolve spec.forProvider.projectIdRef
	rsp, err := r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.GroupID),
		Reference:    mg.Spec.ForProvider.GroupIDRef,
		Selector:     mg.Spec.ForProvider.GroupIDSelector,
		To:           reference.To{Managed: &Group{}, List: &GroupList{}},
		Extract:      GroupID(),
	})

	if err != nil {
		return errors.Wrap(err, "spec.forProvider.groupId")
	}

	resolvedID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider.groupId")
	}

	mg.Spec.ForProvider.GroupID = resolvedID
	mg.Spec.ForProvider.GroupIDRef = rsp.ResolvedReference

	return nil
}

// ResolveReferences of this Deploy Token
func (mg *DeployToken) ResolveReferences(ctx context.Context, c client.Reader) error {
	r := reference.NewAPINamespacedResolver(c, mg)

	// resolve spec.forProvider.projectIdRef
	rsp, err := r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.GroupID),
		Reference:    mg.Spec.ForProvider.GroupIDRef,
		Selector:     mg.Spec.ForProvider.GroupIDSelector,
		To:           reference.To{Managed: &Group{}, List: &GroupList{}},
		Extract:      GroupID(),
	})

	if err != nil {
		return errors.Wrap(err, "spec.forProvider.groupId")
	}

	resolvedID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider.groupId")
	}

	mg.Spec.ForProvider.GroupID = resolvedID
	mg.Spec.ForProvider.GroupIDRef = rsp.ResolvedReference

	return nil
}

// ResolveReferences of this Access Token
func (mg *AccessToken) ResolveReferences(ctx context.Context, c client.Reader) error {
	r := reference.NewAPINamespacedResolver(c, mg)

	// resolve spec.forProvider.groupIdRef
	rsp, err := r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.GroupID),
		Reference:    mg.Spec.ForProvider.GroupIDRef,
		Selector:     mg.Spec.ForProvider.GroupIDSelector,
		To:           reference.To{Managed: &Group{}, List: &GroupList{}},
		Extract:      GroupID(),
	})

	if err != nil {
		return errors.Wrap(err, "spec.forProvider.groupId")
	}

	resolvedID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider.groupId")
	}

	mg.Spec.ForProvider.GroupID = resolvedID
	mg.Spec.ForProvider.GroupIDRef = rsp.ResolvedReference

	return nil
}

// ResolveReferences of this Group.
func (mg *Group) ResolveReferences(ctx context.Context, c client.Reader) error {
	r := reference.NewAPINamespacedResolver(c, mg)

	var rsp reference.NamespacedResolutionResponse
	var err error

	var idstrp *string
	if mg.Spec.ForProvider.ParentID != nil {
		str := strconv.FormatInt(*mg.Spec.ForProvider.ParentID, 10)
		idstrp = &str
	}

	rsp, err = r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: ptr.Deref(idstrp, ""),
		Extract:      GroupID(),
		Reference:    mg.Spec.ForProvider.ParentIDRef,
		Selector:     mg.Spec.ForProvider.ParentIDSelector,
		To: reference.To{
			List:    &GroupList{},
			Managed: &Group{},
		},
	})
	if err != nil {
		return errors.Wrap(err, "mg.Spec.ForProvider.ParentID")
	}

	id, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "mg.Spec.ForProvider.ParentID")
	}

	mg.Spec.ForProvider.ParentID = id
	mg.Spec.ForProvider.ParentIDRef = rsp.ResolvedReference

	for i3 := 0; i3 < len(mg.Spec.ForProvider.SharedWithGroups); i3++ {
		rsp, err = r.Resolve(ctx, reference.NamespacedResolutionRequest{
			CurrentValue: fromPtrValue(mg.Spec.ForProvider.SharedWithGroups[i3].GroupID),
			Extract:      GroupID(),
			Reference:    mg.Spec.ForProvider.SharedWithGroups[i3].GroupIDRef,
			Selector:     mg.Spec.ForProvider.SharedWithGroups[i3].GroupIDSelector,
			To: reference.To{
				List:    &GroupList{},
				Managed: &Group{},
			},
		})
		if err != nil {
			return errors.Wrap(err, "mg.Spec.ForProvider.SharedWithGroups[i3].GroupID")
		}

		id, err := toPtrValue(rsp.ResolvedValue)
		if err != nil {
			return errors.Wrap(err, "mg.Spec.ForProvider.SharedWithGroups[i3].GroupID")
		}
		mg.Spec.ForProvider.SharedWithGroups[i3].GroupID = id
		mg.Spec.ForProvider.SharedWithGroups[i3].GroupIDRef = rsp.ResolvedReference

	}

	return nil
}

// ResolveReferences of this SamlGroupLink
func (mg *SamlGroupLink) ResolveReferences(ctx context.Context, c client.Reader) error {
	r := reference.NewAPINamespacedResolver(c, mg)

	// resolve spec.forProvider.groupIdRef
	rsp, err := r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.GroupID),
		Reference:    mg.Spec.ForProvider.GroupIDRef,
		Selector:     mg.Spec.ForProvider.GroupIDSelector,
		To:           reference.To{Managed: &Group{}, List: &GroupList{}},
		Extract:      GroupID(),
	})

	if err != nil {
		return errors.Wrap(err, "spec.forProvider.groupId")
	}

	resolvedID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider.groupId")
	}

	mg.Spec.ForProvider.GroupID = resolvedID
	mg.Spec.ForProvider.GroupIDRef = rsp.ResolvedReference

	return nil
}

// ResolveReferences of this LdapGroupLink
func (mg *LdapGroupLink) ResolveReferences(ctx context.Context, c client.Reader) error {
	r := reference.NewAPINamespacedResolver(c, mg)

	// resolve spec.forProvider.groupIdRef
	rsp, err := r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.GroupID),
		Reference:    mg.Spec.ForProvider.GroupIDRef,
		Selector:     mg.Spec.ForProvider.GroupIDSelector,
		To:           reference.To{Managed: &Group{}, List: &GroupList{}},
		Extract:      GroupID(),
	})

	if err != nil {
		return errors.Wrap(err, "spec.forProvider.groupId")
	}

	resolvedID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider.groupId")
	}

	mg.Spec.ForProvider.GroupID = resolvedID
	mg.Spec.ForProvider.GroupIDRef = rsp.ResolvedReference

	return nil
}

// ResolveReferences of this Runner
func (mg *Runner) ResolveReferences(ctx context.Context, c client.Reader) error {
	r := reference.NewAPINamespacedResolver(c, mg)

	// resolve spec.forProvider.groupIdRef
	rsp, err := r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.GroupID),
		Reference:    mg.Spec.ForProvider.GroupIDRef,
		Selector:     mg.Spec.ForProvider.GroupIDSelector,
		To:           reference.To{Managed: &Group{}, List: &GroupList{}},
		Extract:      GroupID(),
	})

	if err != nil {
		return errors.Wrap(err, "spec.forProvider.groupId")
	}

	resolvedID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider.groupId")
	}

	mg.Spec.ForProvider.GroupID = resolvedID
	mg.Spec.ForProvider.GroupIDRef = rsp.ResolvedReference

	return nil
}

// ResolveReferences of this Badge
func (mg *Badge) ResolveReferences(ctx context.Context, c client.Reader) error {
	r := reference.NewAPINamespacedResolver(c, mg)

	// resolve spec.forProvider.groupIdRef
	rsp, err := r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.GroupID),
		Reference:    mg.Spec.ForProvider.GroupIDRef,
		Selector:     mg.Spec.ForProvider.GroupIDSelector,
		To:           reference.To{Managed: &Group{}, List: &GroupList{}},
		Extract:      GroupID(),
	})

	if err != nil {
		return errors.Wrap(err, "spec.forProvider.groupId")
	}

	resolvedID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider.groupId")
	}

	mg.Spec.ForProvider.GroupID = resolvedID
	mg.Spec.ForProvider.GroupIDRef = rsp.ResolvedReference

	return nil
}

// ResolveReferences of this Label
func (mg *Label) ResolveReferences(ctx context.Context, c client.Reader) error {
	r := reference.NewAPINamespacedResolver(c, mg)

	// resolve spec.forProvider.groupIdRef
	rsp, err := r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.GroupID),
		Reference:    mg.Spec.ForProvider.GroupIDRef,
		Selector:     mg.Spec.ForProvider.GroupIDSelector,
		To:           reference.To{Managed: &Group{}, List: &GroupList{}},
		Extract:      GroupID(),
	})

	if err != nil {
		return errors.Wrap(err, "spec.forProvider.groupId")
	}

	resolvedID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider.groupId")
	}

	mg.Spec.ForProvider.GroupID = resolvedID
	mg.Spec.ForProvider.GroupIDRef = rsp.ResolvedReference

	return nil
}

// ResolveReferences of this ServiceAccount
func (mg *ServiceAccount) ResolveReferences(ctx context.Context, c client.Reader) error {
	r := reference.NewAPINamespacedResolver(c, mg)

	// resolve spec.forProvider.groupIdRef
	rsp, err := r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.GroupID),
		Reference:    mg.Spec.ForProvider.GroupIDRef,
		Selector:     mg.Spec.ForProvider.GroupIDSelector,
		To:           reference.To{Managed: &Group{}, List: &GroupList{}},
		Extract:      GroupID(),
	})

	if err != nil {
		return errors.Wrap(err, "spec.forProvider.groupId")
	}

	resolvedID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider.groupId")
	}

	mg.Spec.ForProvider.GroupID = resolvedID
	mg.Spec.ForProvider.GroupIDRef = rsp.ResolvedReference

	return nil
}

// ResolveReferences of this ServiceAccountAccessToken
func (mg *ServiceAccountAccessToken) ResolveReferences(ctx context.Context, c client.Reader) error {
	r := reference.NewAPINamespacedResolver(c, mg)

	// resolve spec.forProvider.groupIdRef
	rsp, err := r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.GroupID),
		Reference:    mg.Spec.ForProvider.GroupIDRef,
		Selector:     mg.Spec.ForProvider.GroupIDSelector,
		To:           reference.To{Managed: &Group{}, List: &GroupList{}},
		Extract:      GroupID(),
	})

	if err != nil {
		return errors.Wrap(err, "spec.forProvider.groupId")
	}

	resolvedID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider.groupId")
	}

	mg.Spec.ForProvider.GroupID = resolvedID
	mg.Spec.ForProvider.GroupIDRef = rsp.ResolvedReference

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

// ResolveReferences of this IntegrationHarbor
func (mg *IntegrationHarbor) ResolveReferences(ctx context.Context, c client.Reader) error {
	r := reference.NewAPINamespacedResolver(c, mg)

	// resolve spec.forProvider.groupIdRef
	rsp, err := r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.GroupID),
		Reference:    mg.Spec.ForProvider.GroupIDRef,
		Selector:     mg.Spec.ForProvider.GroupIDSelector,
		To:           reference.To{Managed: &Group{}, List: &GroupList{}},
		Extract:      GroupID(),
	})

	if err != nil {
		return errors.Wrap(err, "spec.forProvider.groupId")
	}

	resolvedID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider.groupId")
	}

	mg.Spec.ForProvider.GroupID = resolvedID
	mg.Spec.ForProvider.GroupIDRef = rsp.ResolvedReference

	return nil
}

// ResolveReferences of this IntegrationMattermost
func (mg *IntegrationMattermost) ResolveReferences(ctx context.Context, c client.Reader) error {
	r := reference.NewAPINamespacedResolver(c, mg)

	// resolve spec.forProvider.groupIdRef
	rsp, err := r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.GroupID),
		Reference:    mg.Spec.ForProvider.GroupIDRef,
		Selector:     mg.Spec.ForProvider.GroupIDSelector,
		To:           reference.To{Managed: &Group{}, List: &GroupList{}},
		Extract:      reference.ExternalName(),
	})

	if err != nil {
		return errors.Wrap(err, "spec.forProvider.groupId")
	}

	resolvedID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider.groupId")
	}

	mg.Spec.ForProvider.GroupID = resolvedID
	mg.Spec.ForProvider.GroupIDRef = rsp.ResolvedReference

	return nil
}

// ResolveReferences of this GroupShare
func (mg *GroupShare) ResolveReferences(ctx context.Context, c client.Reader) error {
	r := reference.NewAPINamespacedResolver(c, mg)

	// resolve spec.forProvider.sharedGroupIdRef
	rsp, err := r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.SharedGroupID),
		Reference:    mg.Spec.ForProvider.SharedGroupIDRef,
		Selector:     mg.Spec.ForProvider.SharedGroupIDSelector,
		To:           reference.To{Managed: &Group{}, List: &GroupList{}},
		Extract:      reference.ExternalName(),
	})
	if err != nil {
		return errors.Wrap(err, "spec.forProvider.sharedGroupId")
	}
	sharedGroupID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider.sharedGroupId")
	}
	mg.Spec.ForProvider.SharedGroupID = sharedGroupID
	mg.Spec.ForProvider.SharedGroupIDRef = rsp.ResolvedReference

	// resolve spec.forProvider.invitedGroupIdRef
	rsp, err = r.Resolve(ctx, reference.NamespacedResolutionRequest{
		CurrentValue: fromPtrValue(mg.Spec.ForProvider.InvitedGroupID),
		Reference:    mg.Spec.ForProvider.InvitedGroupIDRef,
		Selector:     mg.Spec.ForProvider.InvitedGroupIDSelector,
		To:           reference.To{Managed: &Group{}, List: &GroupList{}},
		Extract:      reference.ExternalName(),
	})
	if err != nil {
		return errors.Wrap(err, "spec.forProvider.invitedGroupId")
	}
	invitedGroupID, err := toPtrValue(rsp.ResolvedValue)
	if err != nil {
		return errors.Wrap(err, "spec.forProvider.invitedGroupId")
	}
	mg.Spec.ForProvider.InvitedGroupID = invitedGroupID
	mg.Spec.ForProvider.InvitedGroupIDRef = rsp.ResolvedReference

	return nil
}
