// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package delete_test

import (
	"errors"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/codesphere-cloud/cs-go/api"
	"github.com/codesphere-cloud/cs-go/cli/cmd"
	deletecmd "github.com/codesphere-cloud/cs-go/cli/cmd/delete"
	"github.com/codesphere-cloud/cs-go/cli/cmd/shared"
)

var _ = Describe("DeleteOrganization", func() {
	const orgId = "8316ee2f-87f8-424e-b925-7382dc50d662"
	var (
		client *cmd.MockClient
		env    *cmd.MockEnv
		prompt *deletecmd.MockPrompt
		opts   *cmd.GlobalOptions
		c      *deletecmd.DeleteOrganizationCmd
		orgs   []api.Organization
	)
	BeforeEach(func() {
		client = cmd.NewMockClient(GinkgoT())
		env = cmd.NewMockEnv(GinkgoT())
		prompt = deletecmd.NewMockPrompt(GinkgoT())
		opts = &cmd.GlobalOptions{OrgId: orgId, Env: env}
		c = &deletecmd.DeleteOrganizationCmd{
			Opts:          deletecmd.DeleteOrganizationOpts{RootOptions: opts},
			Prompt:        prompt,
			ClientFactory: func(shared.RootOptions) (cmd.Client, error) { return client, nil },
		}
		orgs = []api.Organization{
			{Id: "d90e5f82-445e-4397-a90e-74d55cd4be3c", Name: "other"},
			{Id: orgId, Name: "acme"},
		}
	})

	It("deletes after the organization name is confirmed", func() {
		client.EXPECT().ListAllOrganizations().Return(orgs, nil).Once()
		prompt.EXPECT().InputPrompt("Confirmation delete").Return("acme").Once()
		client.EXPECT().DeleteOrganization(orgId).Return(nil).Once()
		Expect(c.RunE(nil, nil)).To(Succeed())
	})
	It("matches the organization ID case-insensitively", func() {
		opts.OrgId = strings.ToUpper(orgId)
		client.EXPECT().ListAllOrganizations().Return(orgs, nil).Once()
		prompt.EXPECT().InputPrompt("Confirmation delete").Return("acme").Once()
		client.EXPECT().DeleteOrganization(strings.ToUpper(orgId)).Return(nil).Once()
		Expect(c.RunE(nil, nil)).To(Succeed())
	})
	It("aborts when the confirmation does not match", func() {
		client.EXPECT().ListAllOrganizations().Return(orgs, nil).Once()
		prompt.EXPECT().InputPrompt("Confirmation delete").Return("other").Once()
		Expect(c.RunE(nil, nil)).To(MatchError("confirmation failed"))
	})
	It("fails when the organization does not exist", func() {
		client.EXPECT().ListAllOrganizations().Return(orgs[:1], nil).Once()
		Expect(c.RunE(nil, nil)).To(MatchError("organization " + orgId + " not found"))
	})
	It("fails when the organization lookup fails", func() {
		client.EXPECT().ListAllOrganizations().Return(nil, errors.New("forbidden")).Once()
		Expect(c.RunE(nil, nil)).To(MatchError("failed to look up organization " + orgId + ": forbidden"))
	})
	It("skips the prompt with --yes", func() {
		c.Opts.Confirmed = true
		client.EXPECT().DeleteOrganization(orgId).Return(nil).Once()
		Expect(c.RunE(nil, nil)).To(Succeed())
	})
	It("preserves API failures", func() {
		c.Opts.Confirmed = true
		client.EXPECT().DeleteOrganization(orgId).Return(errors.New("forbidden")).Once()
		Expect(c.RunE(nil, nil)).To(MatchError("failed to delete organization: forbidden"))
	})
	It("requires an organization", func() {
		opts.OrgId = ""
		env.EXPECT().GetOrgId().Return("").Once()
		Expect(c.RunE(nil, nil)).To(MatchError(ContainSubstring("organization ID not set")))
	})
})
