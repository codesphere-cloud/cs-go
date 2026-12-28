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

var _ = Describe("AddClusterAdmin", func() {
	var client *cmd.MockClient
	var c *subject.AddClusterAdminCmd
	BeforeEach(func() {
		client = cmd.NewMockClient(GinkgoT())
		c = &subject.AddClusterAdminCmd{
			Opts:          subject.AddClusterAdminOpts{RootOptions: &cmd.GlobalOptions{}, Email: "admin@example.com"},
			ClientFactory: func(shared.RootOptions) (cmd.Client, error) { return client, nil },
		}
	})
	It("calls the API with the email", func() {
		client.EXPECT().AddClusterAdmin("admin@example.com").Return(nil).Once()
		Expect(c.RunE(nil, nil)).To(Succeed())
	})
	It("rejects invalid emails without an API call", func() {
		c.Opts.Email = "Admin <admin@example.com>"
		Expect(c.RunE(nil, nil)).To(MatchError("invalid email address"))
	})
	It("preserves API failures", func() {
		client.EXPECT().AddClusterAdmin("admin@example.com").Return(errors.New("forbidden")).Once()
		Expect(c.RunE(nil, nil)).To(MatchError("failed to add cluster admin: forbidden"))
	})
	It("reports client creation failures", func() {
		c.ClientFactory = func(shared.RootOptions) (cmd.Client, error) { return nil, errors.New("no token") }
		Expect(c.RunE(nil, nil)).To(MatchError("failed to create Codesphere client: no token"))
	})
})
