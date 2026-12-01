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

package groups

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane-contrib/provider-gitlab/pkg/common"
	"github.com/crossplane-contrib/provider-gitlab/pkg/namespaced/controller/groups/accesstokens"
	"github.com/crossplane-contrib/provider-gitlab/pkg/namespaced/controller/groups/badges"
	"github.com/crossplane-contrib/provider-gitlab/pkg/namespaced/controller/groups/deploytokens"
	"github.com/crossplane-contrib/provider-gitlab/pkg/namespaced/controller/groups/groups"
	"github.com/crossplane-contrib/provider-gitlab/pkg/namespaced/controller/groups/groupshares"
	"github.com/crossplane-contrib/provider-gitlab/pkg/namespaced/controller/groups/hooks"
	integrationharbor "github.com/crossplane-contrib/provider-gitlab/pkg/namespaced/controller/groups/integrationharbor"
	integrationmattermost "github.com/crossplane-contrib/provider-gitlab/pkg/namespaced/controller/groups/integrationmattermost"
	"github.com/crossplane-contrib/provider-gitlab/pkg/namespaced/controller/groups/labels"
	"github.com/crossplane-contrib/provider-gitlab/pkg/namespaced/controller/groups/ldapgrouplinks"
	"github.com/crossplane-contrib/provider-gitlab/pkg/namespaced/controller/groups/members"
	"github.com/crossplane-contrib/provider-gitlab/pkg/namespaced/controller/groups/runners"
	"github.com/crossplane-contrib/provider-gitlab/pkg/namespaced/controller/groups/samlgrouplinks"
	"github.com/crossplane-contrib/provider-gitlab/pkg/namespaced/controller/groups/serviceaccountaccesstokens"
	"github.com/crossplane-contrib/provider-gitlab/pkg/namespaced/controller/groups/serviceaccounts"
	"github.com/crossplane-contrib/provider-gitlab/pkg/namespaced/controller/groups/variables"
)

// Setup all group controllers
func Setup(mgr ctrl.Manager, o common.ControllerOptions) error {
	for _, setup := range []func(ctrl.Manager, common.ControllerOptions) error{
		groups.SetupGroup,
		members.SetupMember,
		accesstokens.SetupAccessToken,
		deploytokens.SetupDeployToken,
		variables.SetupVariable,
		samlgrouplinks.SetupSamlGroupLink,
		ldapgrouplinks.SetupLdapGroupLink,
		runners.SetupRunner,
		badges.SetupBadge,
		serviceaccounts.SetupServiceAccount,
		serviceaccountaccesstokens.SetupServiceAccountAccessToken,
		hooks.SetupHook,
		integrationharbor.SetupIntegrationHarbor,
		integrationmattermost.SetupIntegrationMattermost,
		groupshares.SetupGroupShare,
		labels.SetupLabel,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated creates all Gitlab API controllers with the supplied logger and adds
// them to the supplied manager with CRD gate support for SafeStart.
func SetupGated(mgr ctrl.Manager, o common.ControllerOptions) error {
	for _, setup := range []func(ctrl.Manager, common.ControllerOptions) error{
		groups.SetupGroupGated,
		members.SetupMemberGated,
		accesstokens.SetupAccessTokenGated,
		deploytokens.SetupDeployTokenGated,
		variables.SetupVariableGated,
		samlgrouplinks.SetupSamlGroupLinkGated,
		ldapgrouplinks.SetupLdapGroupLinkGated,
		runners.SetupRunnerGated,
		badges.SetupBadgeGated,
		serviceaccounts.SetupServiceAccountGated,
		serviceaccountaccesstokens.SetupServiceAccountAccessTokenGated,
		hooks.SetupHookGated,
		integrationharbor.SetupIntegrationHarborGated,
		integrationmattermost.SetupIntegrationMattermostGated,
		groupshares.SetupGroupShareGated,
		labels.SetupLabelGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}
