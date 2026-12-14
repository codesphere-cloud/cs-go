// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package add_test

import (
	"errors"

	"github.com/codesphere-cloud/cs-go/cli/cmd"
	subject "github.com/codesphere-cloud/cs-go/cli/cmd/add"
	"github.com/codesphere-cloud/cs-go/cli/cmd/shared"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("AddIdpMapping", func() {
	const orgId = "8316ee2f-87f8-424e-b925-7382dc50d662"
	var client *cmd.MockClient
	var env *cmd.MockEnv
	var opts *cmd.GlobalOptions
	var c *subject.AddIdpMappingCmd
	BeforeEach(func() {
		client = cmd.NewMockClient(GinkgoT())
		env = cmd.NewMockEnv(GinkgoT())
		opts = &cmd.GlobalOptions{OrgId: orgId, Env: env}
		c = &subject.AddIdpMappingCmd{
			Opts:          subject.AddIdpMappingOpts{RootOptions: opts, ClaimKey: "groups", ClaimValue: "dev"},
			ClientFactory: func(shared.RootOptions) (cmd.Client, error) { return client, nil },
		}
	})
	It("calls the API with the claim and organization", func() {
		client.EXPECT().AddIdpMapping("groups", "dev", orgId).Return(nil).Once()
		Expect(c.RunE(nil, nil)).To(Succeed())
	})
	It("requires an organization", func() {
		opts.OrgId = ""
		env.EXPECT().GetOrgId().Return("").Once()
		Expect(c.RunE(nil, nil)).To(MatchError(ContainSubstring("organization ID not set")))
	})
	It("rejects blank claims without an API call", func() {
		c.Opts.ClaimValue = " "
		Expect(c.RunE(nil, nil)).To(MatchError("claim value cannot be empty"))
	})
	It("preserves API failures", func() {
		client.EXPECT().AddIdpMapping("groups", "dev", orgId).Return(errors.New("conflict")).Once()
		Expect(c.RunE(nil, nil)).To(MatchError("failed to add IdP mapping: conflict"))
	})
	It("reports client creation failures", func() {
		c.ClientFactory = func(shared.RootOptions) (cmd.Client, error) { return nil, errors.New("no token") }
		Expect(c.RunE(nil, nil)).To(MatchError("failed to create Codesphere client: no token"))
	})
})
