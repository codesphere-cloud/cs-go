// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package cmd_test

import (
	"fmt"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/codesphere-cloud/cs-go/v2/api"
	"github.com/codesphere-cloud/cs-go/v2/cli/cmd"
)

var _ = Describe("GenerateWorkspacePath", func() {
	var (
		mockEnv     *cmd.MockEnv
		mockClient  *cmd.MockClient
		mockBrowser *cmd.MockBrowser
		o           *cmd.OpenWorkspaceCmd
		wsId        int
		groupId     int
	)

	JustBeforeEach(func() {
		mockClient = cmd.NewMockClient(GinkgoT())
		mockBrowser = cmd.NewMockBrowser(GinkgoT())
		mockEnv = cmd.NewMockEnv(GinkgoT())
		wsId = 42
		groupId = 21
		o = &cmd.OpenWorkspaceCmd{
			Opts: &cmd.GlobalOptions{
				Env:         mockEnv,
				WorkspaceId: wsId,
			},
		}
	})

	It("queries the workspace and opens the IDE path", func() {
		mockClient.EXPECT().GetWorkspace(wsId).Return(api.Workspace{
			Id:              wsId,
			ResourceGroupId: groupId,
		}, nil)
		mockBrowser.EXPECT().OpenIde(fmt.Sprintf("resource-groups/%d/workspaces/%d", groupId, wsId)).Return(nil)
		err := o.OpenWorkspace(mockBrowser, mockClient, wsId)
		Expect(err).ToNot(HaveOccurred())

	})

})
