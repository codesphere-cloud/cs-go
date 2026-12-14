// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package shared_test

import (
	"github.com/codesphere-cloud/cs-go/cli/cmd/shared"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/spf13/cobra"
)

var _ = Describe("ValidateClaim", func() {
	It("accepts a non-blank claim", func() {
		Expect(shared.ValidateClaim("groups", "dev")).To(Succeed())
	})
	It("rejects a blank claim key", func() {
		Expect(shared.ValidateClaim(" ", "dev")).To(MatchError("claim key cannot be empty"))
	})
	It("rejects a blank claim value", func() {
		Expect(shared.ValidateClaim("groups", "")).To(MatchError("claim value cannot be empty"))
	})
})

var _ = Describe("AddClaimFlags", func() {
	It("binds both flags and marks them required", func() {
		c := &cobra.Command{}
		var key, value string
		shared.AddClaimFlags(c, &key, &value)
		Expect(c.ParseFlags([]string{"--claim-key", "groups", "--claim-value", "dev"})).To(Succeed())
		Expect(key).To(Equal("groups"))
		Expect(value).To(Equal("dev"))
		Expect(c.Flags().Lookup("claim-key").Annotations).To(HaveKey(cobra.BashCompOneRequiredFlag))
		Expect(c.Flags().Lookup("claim-value").Annotations).To(HaveKey(cobra.BashCompOneRequiredFlag))
	})
})
