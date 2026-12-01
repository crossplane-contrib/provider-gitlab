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
	"strconv"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	v2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/google/go-cmp/cmp"
	"github.com/pkg/errors"
	gitlab "gitlab.com/gitlab-org/api/client-go/v3"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/crossplane-contrib/provider-gitlab/apis/namespaced/projects/v1alpha1"
	"github.com/crossplane-contrib/provider-gitlab/pkg/common"
	"github.com/crossplane-contrib/provider-gitlab/pkg/namespaced/clients"
	"github.com/crossplane-contrib/provider-gitlab/pkg/namespaced/clients/projects"
)

const (
	errNotLabel          = "managed resource is not a Gitlab label custom resource"
	errInvalidExternalID = "external name is not a valid label ID"
	errGetFailed         = "cannot get Gitlab label"
	errCreateFailed      = "cannot create Gitlab label"
	errUpdateFailed      = "cannot update Gitlab label"
	errDeleteFailed      = "cannot delete Gitlab label"
	errProjectIDMissing  = "ProjectID is missing"
	errAdoptFailed       = "cannot adopt Gitlab label with the given ID"
	errInheritedLabel    = "label is inherited from a group; manage it with a groups Label"
)

// SetupLabel adds a controller that reconciles project Labels.
func SetupLabel(mgr ctrl.Manager, o common.ControllerOptions) error {
	name := managed.ControllerName(v1alpha1.LabelGroupKind)

	r := common.NewReconciler(mgr, o, name,
		resource.ManagedKind(v1alpha1.LabelGroupVersionKind),
		managed.WithExternalConnector(&connector{kube: mgr.GetClient(), newGitlabClientFn: projects.NewLabelClient}),
		managed.WithInitializers(),
	)

	if err := common.AddMRStateRecorder(mgr, o, &v1alpha1.LabelList{}); err != nil {
		return err
	}

	return ctrl.NewControllerManagedBy(mgr).
		Named(name).
		WithOptions(o.ForControllerRuntime()).
		For(&v1alpha1.Label{}).
		Complete(r)
}

// SetupLabelGated adds a controller with CRD gate support.
func SetupLabelGated(mgr ctrl.Manager, o common.ControllerOptions) error {
	o.Gate.Register(func() {
		if err := SetupLabel(mgr, o); err != nil {
			mgr.GetLogger().Error(err, "unable to setup reconciler", "gvk", v1alpha1.LabelGroupVersionKind.String())
		}
	}, v1alpha1.LabelGroupVersionKind)
	return nil
}

type connector struct {
	kube              client.Client
	newGitlabClientFn func(cfg common.Config) projects.LabelClient
}

func (c *connector) Connect(ctx context.Context, mg resource.Managed) (managed.ExternalClient, error) {
	cr, ok := mg.(*v1alpha1.Label)
	if !ok {
		return nil, errors.New(errNotLabel)
	}
	cfg, err := common.GetConfig(ctx, c.kube, cr)
	if err != nil {
		return nil, err
	}
	return &external{kube: c.kube, client: c.newGitlabClientFn(*cfg)}, nil
}

type external struct {
	kube   client.Client
	client projects.LabelClient
}

func labelID(cr *v1alpha1.Label) (int64, error) {
	id, err := strconv.ParseInt(meta.GetExternalName(cr), 10, 64)
	if err != nil {
		return 0, errors.New(errInvalidExternalID)
	}
	return id, nil
}

func (e *external) Observe(ctx context.Context, mg resource.Managed) (managed.ExternalObservation, error) {
	cr, ok := mg.(*v1alpha1.Label)
	if !ok {
		return managed.ExternalObservation{}, errors.New(errNotLabel)
	}
	if cr.Spec.ForProvider.ProjectID == nil {
		return managed.ExternalObservation{}, errors.New(errProjectIDMissing)
	}

	if meta.GetExternalName(cr) == "" {
		return managed.ExternalObservation{ResourceExists: false}, nil
	}

	id, err := labelID(cr)
	if err != nil {
		return managed.ExternalObservation{}, err
	}

	label, res, err := e.client.GetLabel(*cr.Spec.ForProvider.ProjectID, id, gitlab.WithContext(ctx))
	if err != nil {
		if clients.IsResponseNotFound(res) {
			return managed.ExternalObservation{}, nil
		}
		return managed.ExternalObservation{}, errors.Wrap(err, errGetFailed)
	}
	if !label.IsProjectLabel {
		return managed.ExternalObservation{}, errors.New(errInheritedLabel)
	}

	current := cr.Spec.ForProvider.DeepCopy()
	lateInitializeLabel(&cr.Spec.ForProvider, label)

	cr.Status.AtProvider = projects.GenerateLabelObservation(label)
	cr.Status.SetConditions(v2.Available())

	return managed.ExternalObservation{
		ResourceExists:          true,
		ResourceUpToDate:        projects.IsLabelUpToDate(&cr.Spec.ForProvider, label),
		ResourceLateInitialized: !cmp.Equal(current, &cr.Spec.ForProvider),
	}, nil
}

// Create creates the label, or adopts the existing label given by ID.
func (e *external) Create(ctx context.Context, mg resource.Managed) (managed.ExternalCreation, error) {
	cr, ok := mg.(*v1alpha1.Label)
	if !ok {
		return managed.ExternalCreation{}, errors.New(errNotLabel)
	}
	if cr.Spec.ForProvider.ProjectID == nil {
		return managed.ExternalCreation{}, errors.Wrap(errors.New(errProjectIDMissing), errCreateFailed)
	}

	cr.Status.SetConditions(v2.Creating())

	if cr.Spec.ForProvider.ID != nil {
		label, _, err := e.client.GetLabel(*cr.Spec.ForProvider.ProjectID, *cr.Spec.ForProvider.ID, gitlab.WithContext(ctx))
		if err != nil {
			return managed.ExternalCreation{}, errors.Wrap(err, errAdoptFailed)
		}
		if !label.IsProjectLabel {
			return managed.ExternalCreation{}, errors.Wrap(errors.New(errInheritedLabel), errAdoptFailed)
		}
		meta.SetExternalName(cr, strconv.FormatInt(label.ID, 10))
		return managed.ExternalCreation{}, nil
	}

	label, _, err := e.client.CreateLabel(
		*cr.Spec.ForProvider.ProjectID,
		projects.GenerateCreateLabelOptions(&cr.Spec.ForProvider),
		gitlab.WithContext(ctx),
	)
	if err != nil {
		return managed.ExternalCreation{}, errors.Wrap(err, errCreateFailed)
	}

	meta.SetExternalName(cr, strconv.FormatInt(label.ID, 10))
	return managed.ExternalCreation{}, nil
}

// Update updates the label to match the managed resource.
func (e *external) Update(ctx context.Context, mg resource.Managed) (managed.ExternalUpdate, error) {
	cr, ok := mg.(*v1alpha1.Label)
	if !ok {
		return managed.ExternalUpdate{}, errors.New(errNotLabel)
	}
	if cr.Spec.ForProvider.ProjectID == nil {
		return managed.ExternalUpdate{}, errors.New(errProjectIDMissing)
	}
	id, err := labelID(cr)
	if err != nil {
		return managed.ExternalUpdate{}, err
	}

	_, _, err = e.client.UpdateLabel(
		*cr.Spec.ForProvider.ProjectID,
		id,
		projects.GenerateUpdateLabelOptions(&cr.Spec.ForProvider),
		gitlab.WithContext(ctx),
	)
	if err != nil {
		return managed.ExternalUpdate{}, errors.Wrap(err, errUpdateFailed)
	}
	return managed.ExternalUpdate{}, nil
}

// Delete deletes the label. A label that is already gone counts as deleted.
func (e *external) Delete(ctx context.Context, mg resource.Managed) (managed.ExternalDelete, error) {
	cr, ok := mg.(*v1alpha1.Label)
	if !ok {
		return managed.ExternalDelete{}, errors.New(errNotLabel)
	}
	if cr.Spec.ForProvider.ProjectID == nil {
		return managed.ExternalDelete{}, errors.New(errProjectIDMissing)
	}
	id, err := labelID(cr)
	if err != nil {
		return managed.ExternalDelete{}, err
	}

	res, err := e.client.DeleteLabel(*cr.Spec.ForProvider.ProjectID, id, nil, gitlab.WithContext(ctx))
	if err != nil && !clients.IsResponseNotFound(res) {
		return managed.ExternalDelete{}, errors.Wrap(err, errDeleteFailed)
	}
	return managed.ExternalDelete{}, nil
}

func (e *external) Disconnect(ctx context.Context) error {
	return nil
}

// lateInitializeLabel fills unset optional fields with the values GitLab reports.
func lateInitializeLabel(in *v1alpha1.LabelParameters, label *gitlab.Label) {
	if label == nil {
		return
	}
	in.Description = clients.LateInitializeFromValue(in.Description, label.Description)
	in.Archived = clients.LateInitializeFromValue(in.Archived, label.Archived)
	if in.Priority == nil {
		if p, err := label.Priority.Get(); err == nil {
			in.Priority = &p
		}
	}
}
