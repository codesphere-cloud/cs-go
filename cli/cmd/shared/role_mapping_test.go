// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package shared_test

import (
	"github.com/codesphere-cloud/cs-go/api"
	"github.com/codesphere-cloud/cs-go/cli/cmd/shared"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var _ = Describe("ValidateRoleMapping", func() {
	var mapping api.RoleMappingArgs
	BeforeEach(func() {
		mapping = api.RoleMappingArgs{ClaimKey: "groups", ClaimValue: "dev", ResourceType: "resource_group", ResourceId: "42", Relation: "member"}
	})
	It("accepts a valid mapping", func() {
		Expect(shared.ValidateRoleMapping(mapping)).To(Succeed())
	})
	It("rejects unknown resource types", func() {
		mapping.ResourceType = "team"
		Expect(shared.ValidateRoleMapping(mapping)).To(MatchError(`invalid resource type "team": must be one of organization, resource_group, workspace`))
	})
	It("rejects a blank resource ID", func() {
		mapping.ResourceId = ""
		Expect(shared.ValidateRoleMapping(mapping)).To(MatchError("resource ID cannot be empty"))
	})
	It("rejects unknown relations", func() {
		mapping.Relation = "guest"
		Expect(shared.ValidateRoleMapping(mapping)).To(MatchError(`invalid relation "guest": must be one of owner, member, admin, editor, viewer`))
	})
})

var _ = Describe("AddRoleMappingFlags", func() {
	It("binds all flags to the mapping", func() {
		c := &cobra.Command{}
		var mapping api.RoleMappingArgs
		shared.AddRoleMappingFlags(c, &mapping)
		Expect(c.ParseFlags([]string{"--claim-key", "groups", "--claim-value", "dev", "--resource-type", "workspace", "--resource-id", "7", "--relation", "viewer"})).To(Succeed())
		Expect(mapping).To(Equal(api.RoleMappingArgs{ClaimKey: "groups", ClaimValue: "dev", ResourceType: "workspace", ResourceId: "7", Relation: "viewer"}))
	})
	It("marks all flags as required", func() {
		c := &cobra.Command{}
		shared.AddRoleMappingFlags(c, &api.RoleMappingArgs{})
		c.Flags().VisitAll(func(f *pflag.Flag) {
			Expect(f.Annotations).To(HaveKey(cobra.BashCompOneRequiredFlag), f.Name)
		})
	})
})
