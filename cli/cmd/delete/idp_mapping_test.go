// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package delete_test

import (
	"errors"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/codesphere-cloud/cs-go/cli/cmd"
	deletecmd "github.com/codesphere-cloud/cs-go/cli/cmd/delete"
	"github.com/codesphere-cloud/cs-go/cli/cmd/shared"
)

var _ = Describe("DeleteIdpMapping", func() {
	var client *cmd.MockClient
	var c *deletecmd.DeleteIdpMappingCmd
	BeforeEach(func() {
		client = cmd.NewMockClient(GinkgoT())
		c = &deletecmd.DeleteIdpMappingCmd{
			Opts:          deletecmd.DeleteIdpMappingOpts{RootOptions: &cmd.GlobalOptions{}, ClaimKey: "groups", ClaimValue: "dev"},
			ClientFactory: func(shared.RootOptions) (cmd.Client, error) { return client, nil },
		}
	})
	It("calls the API with the claim", func() {
		client.EXPECT().DeleteIdpMapping("groups", "dev").Return(nil).Once()
		Expect(c.RunE(nil, nil)).To(Succeed())
	})
	It("rejects blank claims without an API call", func() {
		c.Opts.ClaimKey = ""
		Expect(c.RunE(nil, nil)).To(MatchError("claim key cannot be empty"))
	})
	It("preserves API failures", func() {
		client.EXPECT().DeleteIdpMapping("groups", "dev").Return(errors.New("not found")).Once()
		Expect(c.RunE(nil, nil)).To(MatchError("failed to delete IdP mapping: not found"))
	})
	It("reports client creation failures", func() {
		c.ClientFactory = func(shared.RootOptions) (cmd.Client, error) { return nil, errors.New("no token") }
		Expect(c.RunE(nil, nil)).To(MatchError("failed to create Codesphere client: no token"))
	})
})
