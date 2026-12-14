// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package list_test

import (
	"encoding/json"
	"errors"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.yaml.in/yaml/v2"

	"github.com/codesphere-cloud/cs-go/api"
	"github.com/codesphere-cloud/cs-go/cli/cmd"
	listcmd "github.com/codesphere-cloud/cs-go/cli/cmd/list"
	shared "github.com/codesphere-cloud/cs-go/cli/cmd/shared"
)

var _ = Describe("ListRoleMappings", func() {
	const orgId = "8316ee2f-87f8-424e-b925-7382dc50d662"
	var (
		client   *cmd.MockClient
		env      *cmd.MockEnv
		opts     *cmd.GlobalOptions
		l        listcmd.ListRoleMappingsCmd
		expected []api.RoleMapping
	)
	BeforeEach(func() {
		client = cmd.NewMockClient(GinkgoT())
		env = cmd.NewMockEnv(GinkgoT())
		opts = &cmd.GlobalOptions{OrgId: orgId, Env: env}
		l = listcmd.ListRoleMappingsCmd{
			Opts:          &listcmd.ListOptions{RootOptions: opts},
			ClientFactory: func(shared.RootOptions) (cmd.Client, error) { return client, nil },
		}
		expected = []api.RoleMapping{{
			ClaimKey: "groups", ClaimValue: "dev", ResourceType: "resource_group",
			ResourceId: "42", Relation: "member", OrganizationId: orgId,
		}}
	})
	It("lists mappings of the organization via RunE", func() {
		client.EXPECT().ListRoleMappings(orgId).Return(expected, nil).Once()
		Expect(l.RunE(nil, nil)).To(Succeed())
	})
	It("reports client creation failures", func() {
		l.ClientFactory = func(shared.RootOptions) (cmd.Client, error) { return nil, errors.New("no token") }
		Expect(l.RunE(nil, nil)).To(MatchError("failed to create Codesphere client: no token"))
	})
	It("requires an organization", func() {
		opts.OrgId = ""
		env.EXPECT().GetOrgId().Return("").Once()
		Expect(l.RunE(nil, nil)).To(MatchError(ContainSubstring("organization ID not set")))
	})
	It("preserves API failures", func() {
		client.EXPECT().ListRoleMappings(orgId).Return(nil, errors.New("forbidden")).Once()
		Expect(l.RunE(nil, nil)).To(MatchError("failed to list role mappings: forbidden"))
	})
	It("prints JSON", func() {
		l.Opts.OutputFormat = shared.OutputFormatJSON
		client.EXPECT().ListRoleMappings(orgId).Return(expected, nil).Once()
		out := captureStdout(func() {
			_, err := l.ListRoleMappings(client, orgId)
			Expect(err).NotTo(HaveOccurred())
		})
		var actual []api.RoleMapping
		Expect(json.Unmarshal(out, &actual)).To(Succeed())
		Expect(actual).To(Equal(expected))
	})
	It("prints YAML", func() {
		l.Opts.OutputFormat = shared.OutputFormatYAML
		client.EXPECT().ListRoleMappings(orgId).Return(expected, nil).Once()
		out := captureStdout(func() {
			_, err := l.ListRoleMappings(client, orgId)
			Expect(err).NotTo(HaveOccurred())
		})
		var actual []api.RoleMapping
		Expect(yaml.Unmarshal(out, &actual)).To(Succeed())
		Expect(actual).To(Equal(expected))
	})
})
