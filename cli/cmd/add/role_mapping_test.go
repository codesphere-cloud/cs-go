// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package add_test

import (
	"errors"

	"github.com/codesphere-cloud/cs-go/api"
	"github.com/codesphere-cloud/cs-go/cli/cmd"
	subject "github.com/codesphere-cloud/cs-go/cli/cmd/add"
	"github.com/codesphere-cloud/cs-go/cli/cmd/shared"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("AddRoleMapping", func() {
	const orgId = "8316ee2f-87f8-424e-b925-7382dc50d662"
	var client *cmd.MockClient
	var env *cmd.MockEnv
	var opts *cmd.GlobalOptions
	var mapping api.RoleMappingArgs
	var c *subject.AddRoleMappingCmd
	BeforeEach(func() {
		client = cmd.NewMockClient(GinkgoT())
		env = cmd.NewMockEnv(GinkgoT())
		opts = &cmd.GlobalOptions{OrgId: orgId, Env: env}
		mapping = api.RoleMappingArgs{ClaimKey: "groups", ClaimValue: "dev", ResourceType: "resource_group", ResourceId: "42", Relation: "member"}
		c = &subject.AddRoleMappingCmd{
			Opts:          subject.AddRoleMappingOpts{RootOptions: opts, Mapping: mapping},
			ClientFactory: func(shared.RootOptions) (cmd.Client, error) { return client, nil },
		}
	})
	It("calls the API with the organization and mapping", func() {
		client.EXPECT().AddRoleMapping(orgId, mapping).Return(nil).Once()
		Expect(c.RunE(nil, nil)).To(Succeed())
	})
	It("requires an organization", func() {
		opts.OrgId = ""
		env.EXPECT().GetOrgId().Return("").Once()
		Expect(c.RunE(nil, nil)).To(MatchError(ContainSubstring("organization ID not set")))
	})
	It("rejects invalid mappings without an API call", func() {
		c.Opts.Mapping.Relation = "guest"
		Expect(c.RunE(nil, nil)).To(MatchError(ContainSubstring(`invalid relation "guest"`)))
	})
	It("preserves API failures", func() {
		client.EXPECT().AddRoleMapping(orgId, mapping).Return(errors.New("forbidden")).Once()
		Expect(c.RunE(nil, nil)).To(MatchError("failed to add role mapping: forbidden"))
	})
	It("reports client creation failures", func() {
		c.ClientFactory = func(shared.RootOptions) (cmd.Client, error) { return nil, errors.New("no token") }
		Expect(c.RunE(nil, nil)).To(MatchError("failed to create Codesphere client: no token"))
	})
})
