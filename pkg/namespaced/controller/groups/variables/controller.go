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

package variables

import (
	"context"

	"github.com/crossplane/crossplane-runtime/v2/pkg/errors"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	v2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/google/go-cmp/cmp"
	gitlab "gitlab.com/gitlab-org/api/client-go/v3"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/crossplane-contrib/provider-gitlab/apis/namespaced/groups/v1alpha1"
	"github.com/crossplane-contrib/provider-gitlab/pkg/common"
	"github.com/crossplane-contrib/provider-gitlab/pkg/namespaced/clients"
	"github.com/crossplane-contrib/provider-gitlab/pkg/namespaced/clients/groups"
	variables "github.com/crossplane-contrib/provider-gitlab/pkg/namespaced/controller/common/variables"
)

const (
	errNotVariable    = "managed resource is not a Gitlab variable custom resource"
	errGetFailed      = "cannot get Gitlab variable"
	errCreateFailed   = "cannot create Gitlab variable"
	errUpdateFailed   = "cannot update Gitlab variable"
	errDeleteFailed   = "cannot delete Gitlab variable"
	errGroupIDMissing = "GroupID is missing"
)

// SetupVariable adds a controller that reconciles Variables.
func SetupVariable(mgr ctrl.Manager, o common.ControllerOptions) error {
	name := managed.ControllerName(v1alpha1.VariableGroupKind)

	r := common.NewReconciler(mgr, o, name,
		resource.ManagedKind(v1alpha1.VariableGroupVersionKind),
		managed.WithExternalConnector(&connector{kube: mgr.GetClient(), newGitlabClientFn: groups.NewVariableClient}),
		managed.WithInitializers(),
	)

	if err := common.AddMRStateRecorder(mgr, o, &v1alpha1.VariableList{}); err != nil {
		return err
	}

	return ctrl.NewControllerManagedBy(mgr).
		Named(name).
		WithOptions(o.ForControllerRuntime()).
		For(&v1alpha1.Variable{}).
		Complete(r)
}

// SetupVariableGated adds a controller with CRD gate support.
func SetupVariableGated(mgr ctrl.Manager, o common.ControllerOptions) error {
	o.Gate.Register(func() {
		if err := SetupVariable(mgr, o); err != nil {
			mgr.GetLogger().Error(err, "unable to setup reconciler", "gvk", v1alpha1.VariableGroupVersionKind.String())
		}
	}, v1alpha1.VariableGroupVersionKind)
	return nil
}

type connector struct {
	kube              client.Client
	newGitlabClientFn func(cfg common.Config) groups.VariableClient
}

func (c *connector) Connect(ctx context.Context, mg resource.Managed) (managed.ExternalClient, error) {
	cr, ok := mg.(*v1alpha1.Variable)
	if !ok {
		return nil, errors.New(errNotVariable)
	}
	cfg, err := common.GetConfig(ctx, c.kube, cr)
	if err != nil {
		return nil, err
	}
	return &external{kube: c.kube, client: c.newGitlabClientFn(*cfg)}, nil
}

type external struct {
	kube   client.Client
	client groups.VariableClient
}

func (e *external) Observe(ctx context.Context, mg resource.Managed) (managed.ExternalObservation, error) {
	cr, ok := mg.(*v1alpha1.Variable)
	if !ok {
		return managed.ExternalObservation{}, errors.New(errNotVariable)
	}
	if cr.Spec.ForProvider.GroupID == nil {
		return managed.ExternalObservation{}, errors.New(errGroupIDMissing)
	}

	variable, res, err := e.client.GetVariable(
		*cr.Spec.ForProvider.GroupID,
		cr.Spec.ForProvider.Key,
		groups.GenerateGetVariableOptions(&cr.Spec.ForProvider),
		gitlab.WithContext(ctx))
	if err != nil {
		if clients.IsResponseNotFound(res) {
			return managed.ExternalObservation{}, nil
		}
		return managed.ExternalObservation{}, errors.Wrap(err, errGetFailed)
	}

	// Deleting: only need to determine external resource still exists.
	if !cr.ObjectMeta.DeletionTimestamp.IsZero() {
		return managed.ExternalObservation{ResourceExists: true}, nil
	}

	current := cr.Spec.ForProvider.DeepCopy()
	params, err := e.parameters(ctx, cr)
	if err != nil {
		return managed.ExternalObservation{}, errors.Wrap(err, errUpdateFailed)
	}
	cr.Spec.ForProvider.Masked = params.Masked
	cr.Spec.ForProvider.Raw = params.Raw
	groups.LateInitializeVariable(&cr.Spec.ForProvider, variable)

	cr.Status.SetConditions(v2.Available())
	cr.Status.AtProvider = groups.GenerateVariableObservation(variable)

	return managed.ExternalObservation{
		ResourceExists:          true,
		ResourceUpToDate:        groups.IsVariableUpToDate(params, variable),
		ResourceLateInitialized: !cmp.Equal(current, &cr.Spec.ForProvider),
	}, nil
}

func (e *external) Create(ctx context.Context, mg resource.Managed) (managed.ExternalCreation, error) {
	cr, ok := mg.(*v1alpha1.Variable)
	if !ok {
		return managed.ExternalCreation{}, errors.New(errNotVariable)
	}

	params, err := e.parameters(ctx, cr)
	if err != nil {
		return managed.ExternalCreation{}, errors.Wrap(err, errCreateFailed)
	}
	if cr.Spec.ForProvider.GroupID == nil {
		return managed.ExternalCreation{}, errors.New(errGroupIDMissing)
	}

	cr.Status.SetConditions(v2.Creating())
	_, _, err = e.client.CreateVariable(
		*cr.Spec.ForProvider.GroupID,
		groups.GenerateCreateVariableOptions(params),
		gitlab.WithContext(ctx))
	if err != nil {
		return managed.ExternalCreation{}, errors.Wrap(err, errCreateFailed)
	}
	return managed.ExternalCreation{}, nil
}

func (e *external) Update(ctx context.Context, mg resource.Managed) (managed.ExternalUpdate, error) {
	cr, ok := mg.(*v1alpha1.Variable)
	if !ok {
		return managed.ExternalUpdate{}, errors.New(errNotVariable)
	}

	params, err := e.parameters(ctx, cr)
	if err != nil {
		return managed.ExternalUpdate{}, errors.Wrap(err, errUpdateFailed)
	}
	if cr.Spec.ForProvider.GroupID == nil {
		return managed.ExternalUpdate{}, errors.New(errGroupIDMissing)
	}

	_, _, err = e.client.UpdateVariable(
		*cr.Spec.ForProvider.GroupID,
		cr.Spec.ForProvider.Key,
		groups.GenerateUpdateVariableOptions(params),
		gitlab.WithContext(ctx),
	)
	return managed.ExternalUpdate{}, errors.Wrap(err, errUpdateFailed)
}

func (e *external) Delete(ctx context.Context, mg resource.Managed) (managed.ExternalDelete, error) {
	cr, ok := mg.(*v1alpha1.Variable)
	if !ok {
		return managed.ExternalDelete{}, errors.New(errNotVariable)
	}

	if cr.Spec.ForProvider.GroupID == nil {
		return managed.ExternalDelete{}, errors.New(errGroupIDMissing)
	}

	opts := &gitlab.RemoveGroupVariableOptions{
		Filter: nil,
	}

	cr.Status.SetConditions(v2.Deleting())
	_, err := e.client.RemoveVariable(
		*cr.Spec.ForProvider.GroupID,
		cr.Spec.ForProvider.Key,
		opts,
		gitlab.WithContext(ctx),
	)
	return managed.ExternalDelete{}, errors.Wrap(err, errDeleteFailed)
}

func (e *external) Disconnect(ctx context.Context) error {
	// Disconnect is not implemented as it is a new method required by the SDK
	return nil
}

// parameters resolves a Secret value on a copy of the spec. The managed reconciler saves the
// whole object after Create (critical annotations) and after late initialization, so a value
// written into the spec itself would be persisted in plain text.
func (e *external) parameters(ctx context.Context, cr *v1alpha1.Variable) (*v1alpha1.VariableParameters, error) {
	params := cr.Spec.ForProvider.DeepCopy()
	if params.ValueSecretRef != nil {
		if err := variables.UpdateVariableFromSecret(e.kube, cr, ctx, params.ValueSecretRef, &params.CommonVariableParameters); err != nil {
			return nil, err
		}
	}
	return params, nil
}
