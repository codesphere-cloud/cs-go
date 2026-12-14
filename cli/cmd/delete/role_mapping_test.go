// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package delete_test

import (
	"errors"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/codesphere-cloud/cs-go/api"
	"github.com/codesphere-cloud/cs-go/cli/cmd"
	deletecmd "github.com/codesphere-cloud/cs-go/cli/cmd/delete"
	"github.com/codesphere-cloud/cs-go/cli/cmd/shared"
)

var _ = Describe("DeleteRoleMapping", func() {
	const orgId = "8316ee2f-87f8-424e-b925-7382dc50d662"
	var client *cmd.MockClient
	var env *cmd.MockEnv
	var opts *cmd.GlobalOptions
	var mapping api.RoleMappingArgs
	var c *deletecmd.DeleteRoleMappingCmd
	BeforeEach(func() {
		client = cmd.NewMockClient(GinkgoT())
		env = cmd.NewMockEnv(GinkgoT())
		opts = &cmd.GlobalOptions{OrgId: orgId, Env: env}
		mapping = api.RoleMappingArgs{ClaimKey: "groups", ClaimValue: "dev", ResourceType: "workspace", ResourceId: "7", Relation: "viewer"}
		c = &deletecmd.DeleteRoleMappingCmd{
			Opts:          deletecmd.DeleteRoleMappingOpts{RootOptions: opts, Mapping: mapping},
			ClientFactory: func(shared.RootOptions) (cmd.Client, error) { return client, nil },
		}
	})
	It("calls the API with the organization and mapping", func() {
		client.EXPECT().DeleteRoleMapping(orgId, mapping).Return(nil).Once()
		Expect(c.RunE(nil, nil)).To(Succeed())
	})
	It("requires an organization", func() {
		opts.OrgId = ""
		env.EXPECT().GetOrgId().Return("").Once()
		Expect(c.RunE(nil, nil)).To(MatchError(ContainSubstring("organization ID not set")))
	})
	It("rejects invalid mappings without an API call", func() {
		c.Opts.Mapping.ResourceType = "team"
		Expect(c.RunE(nil, nil)).To(MatchError(ContainSubstring(`invalid resource type "team"`)))
	})
	It("preserves API failures", func() {
		client.EXPECT().DeleteRoleMapping(orgId, mapping).Return(errors.New("not found")).Once()
		Expect(c.RunE(nil, nil)).To(MatchError("failed to delete role mapping: not found"))
	})
	It("reports client creation failures", func() {
		c.ClientFactory = func(shared.RootOptions) (cmd.Client, error) { return nil, errors.New("no token") }
		Expect(c.RunE(nil, nil)).To(MatchError("failed to create Codesphere client: no token"))
	})
})
