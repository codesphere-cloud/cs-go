// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package list_test

import (
	"encoding/json"
	"errors"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.yaml.in/yaml/v2"

	"github.com/codesphere-cloud/cs-go/api"
	"github.com/codesphere-cloud/cs-go/cli/cmd"
	listcmd "github.com/codesphere-cloud/cs-go/cli/cmd/list"
	shared "github.com/codesphere-cloud/cs-go/cli/cmd/shared"
)

var _ = Describe("ListIdpMappings", func() {
	var (
		client   *cmd.MockClient
		l        listcmd.ListIdpMappingsCmd
		expected []api.IdpMapping
	)
	BeforeEach(func() {
		client = cmd.NewMockClient(GinkgoT())
		l = listcmd.ListIdpMappingsCmd{
			Opts:          &listcmd.ListOptions{RootOptions: &cmd.GlobalOptions{}},
			ClientFactory: func(shared.RootOptions) (cmd.Client, error) { return client, nil },
		}
		expected = []api.IdpMapping{{
			ClaimKey: "groups", ClaimValue: "dev",
			OrganizationId: "d90e5f82-445e-4397-a90e-74d55cd4be3c",
			CreatedAt:      time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		}}
	})
	It("lists mappings via RunE", func() {
		client.EXPECT().ListIdpMappings().Return(expected, nil).Once()
		Expect(l.RunE(nil, nil)).To(Succeed())
	})
	It("preserves API failures", func() {
		client.EXPECT().ListIdpMappings().Return(nil, errors.New("forbidden")).Once()
		Expect(l.RunE(nil, nil)).To(MatchError("failed to list IdP mappings: forbidden"))
	})
	It("reports client creation failures", func() {
		l.ClientFactory = func(shared.RootOptions) (cmd.Client, error) { return nil, errors.New("no token") }
		Expect(l.RunE(nil, nil)).To(MatchError("failed to create Codesphere client: no token"))
	})
	It("prints JSON", func() {
		l.Opts.OutputFormat = shared.OutputFormatJSON
		client.EXPECT().ListIdpMappings().Return(expected, nil).Once()
		out := captureStdout(func() {
			_, err := l.ListIdpMappings(client)
			Expect(err).NotTo(HaveOccurred())
		})
		var actual []api.IdpMapping
		Expect(json.Unmarshal(out, &actual)).To(Succeed())
		Expect(actual).To(Equal(expected))
	})
	It("prints YAML", func() {
		l.Opts.OutputFormat = shared.OutputFormatYAML
		client.EXPECT().ListIdpMappings().Return(expected, nil).Once()
		out := captureStdout(func() {
			_, err := l.ListIdpMappings(client)
			Expect(err).NotTo(HaveOccurred())
		})
		var actual []api.IdpMapping
		Expect(yaml.Unmarshal(out, &actual)).To(Succeed())
		Expect(actual).To(Equal(expected))
	})
})
