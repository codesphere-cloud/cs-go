// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package cmd_test

import (
	"github.com/codesphere-cloud/cs-go/cli/cmd"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/spf13/cobra"
)

func findCmd(args ...string) *cobra.Command {
	c, rest, err := cmd.GetRootCmd().Find(args)
	Expect(err).NotTo(HaveOccurred())
	Expect(rest).To(BeEmpty())
	Expect(c.RunE).NotTo(BeNil())
	return c
}

var _ = Describe("Cluster commands", func() {
	It("registers delete organization with a --yes flag", func() {
		c := findCmd("delete", "organization")
		Expect(c.Short).To(Equal("Delete organization"))
		Expect(c.ParseFlags([]string{"--yes"})).To(Succeed())
		yes, err := c.Flags().GetBool("yes")
		Expect(err).NotTo(HaveOccurred())
		Expect(yes).To(BeTrue())
	})
	It("registers add cluster-admin with a required email flag", func() {
		c := findCmd("add", "cluster-admin")
		Expect(c.Short).To(Equal("Add cluster admin"))
		Expect(c.Flags().Lookup("email").Annotations).To(HaveKey(cobra.BashCompOneRequiredFlag))
	})
})
