// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package mcpserver_test

import (
	"errors"
	"math"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/stretchr/testify/mock"

	"github.com/codesphere-cloud/cs-go/v2/api"
	apierrors "github.com/codesphere-cloud/cs-go/v2/api/errors"
	mcpserver "github.com/codesphere-cloud/cs-go/v2/mcp-server"
	"github.com/codesphere-cloud/cs-go/v2/pkg/cs"
)

var _ = Describe("wake_up_workspace", func() {
	var client *cs.MockClient

	BeforeEach(func() {
		client = cs.NewMockClient(GinkgoT())
	})

	It("starts a sleeping workspace and reports it running", func() {
		client.EXPECT().GetWorkspace(693630).Return(api.Workspace{Id: 693630}, nil)
		client.EXPECT().WorkspaceStatus(693630).Return(&api.WorkspaceStatus{IsRunning: false}, nil)
		client.EXPECT().StartWorkspace(693630).Return(nil).Once()
		client.EXPECT().WaitForWorkspaceRunning(mock.Anything, mcpserver.DefaultWakeUpTimeout).Return(nil).Once()

		result, err := mcpserver.WakeUpWorkspace(client, mcpserver.WakeUpWorkspaceArgs{WorkspaceId: 693630})

		Expect(err).NotTo(HaveOccurred())
		Expect(result).To(Equal(&mcpserver.WakeUpWorkspaceResult{IsRunning: true, AlreadyRunning: false}))
	})

	It("reports an already running workspace without starting it", func() {
		client.EXPECT().GetWorkspace(42).Return(api.Workspace{Id: 42}, nil)
		client.EXPECT().WorkspaceStatus(42).Return(&api.WorkspaceStatus{IsRunning: true}, nil)

		result, err := mcpserver.WakeUpWorkspace(client, mcpserver.WakeUpWorkspaceArgs{WorkspaceId: 42})

		Expect(err).NotTo(HaveOccurred())
		Expect(result).To(Equal(&mcpserver.WakeUpWorkspaceResult{IsRunning: true, AlreadyRunning: true}))
	})

	It("waits for the given timeoutSeconds", func() {
		timeoutSeconds := 30
		client.EXPECT().GetWorkspace(42).Return(api.Workspace{Id: 42}, nil)
		client.EXPECT().WorkspaceStatus(42).Return(&api.WorkspaceStatus{IsRunning: false}, nil)
		client.EXPECT().StartWorkspace(42).Return(nil)
		client.EXPECT().WaitForWorkspaceRunning(mock.Anything, 30*time.Second).Return(nil).Once()

		_, err := mcpserver.WakeUpWorkspace(client, mcpserver.WakeUpWorkspaceArgs{WorkspaceId: 42, TimeoutSeconds: &timeoutSeconds})

		Expect(err).NotTo(HaveOccurred())
	})

	It("explains a timeout and suggests what to do next", func() {
		timeoutSeconds := 30
		timedOut := apierrors.TimedOut("waiting for workspace (42) to be ready", 30*time.Second)
		client.EXPECT().GetWorkspace(42).Return(api.Workspace{Id: 42}, nil)
		client.EXPECT().WorkspaceStatus(42).Return(&api.WorkspaceStatus{IsRunning: false}, nil)
		client.EXPECT().StartWorkspace(42).Return(nil)
		client.EXPECT().WaitForWorkspaceRunning(mock.Anything, 30*time.Second).Return(timedOut)

		result, err := mcpserver.WakeUpWorkspace(client, mcpserver.WakeUpWorkspaceArgs{WorkspaceId: 42, TimeoutSeconds: &timeoutSeconds})

		Expect(result).To(BeNil())
		Expect(err).To(MatchError(ContainSubstring("workspace 42 was started but is not running after 30s")))
		Expect(err).To(MatchError(ContainSubstring("longer timeoutSeconds")))
		Expect(errors.Is(err, timedOut)).To(BeTrue())
	})

	It("returns a start error with the workspace ID", func() {
		startErr := errors.New("codesphere API returned error 500 (Internal Server Error)")
		client.EXPECT().GetWorkspace(42).Return(api.Workspace{Id: 42}, nil)
		client.EXPECT().WorkspaceStatus(42).Return(&api.WorkspaceStatus{IsRunning: false}, nil)
		client.EXPECT().StartWorkspace(42).Return(startErr)

		result, err := mcpserver.WakeUpWorkspace(client, mcpserver.WakeUpWorkspaceArgs{WorkspaceId: 42})

		Expect(result).To(BeNil())
		Expect(err).To(MatchError(ContainSubstring("failed to wake up workspace 42")))
		Expect(errors.Is(err, startErr)).To(BeTrue())
	})

	It("rejects a timeoutSeconds that is not positive", func() {
		timeoutSeconds := 0

		result, err := mcpserver.WakeUpWorkspace(client, mcpserver.WakeUpWorkspaceArgs{WorkspaceId: 42, TimeoutSeconds: &timeoutSeconds})

		Expect(result).To(BeNil())
		Expect(err).To(MatchError("timeoutSeconds must be between 1 and 3600, got 0"))
	})

	It("rejects a timeoutSeconds above the maximum", func() {
		timeoutSeconds := mcpserver.MaxWakeUpTimeoutSeconds + 1

		result, err := mcpserver.WakeUpWorkspace(client, mcpserver.WakeUpWorkspaceArgs{WorkspaceId: 42, TimeoutSeconds: &timeoutSeconds})

		Expect(result).To(BeNil())
		Expect(err).To(MatchError("timeoutSeconds must be between 1 and 3600, got 3601"))
	})

	It("rejects a timeoutSeconds that would overflow a duration", func() {
		timeoutSeconds := math.MaxInt

		result, err := mcpserver.WakeUpWorkspace(client, mcpserver.WakeUpWorkspaceArgs{WorkspaceId: 42, TimeoutSeconds: &timeoutSeconds})

		Expect(result).To(BeNil())
		Expect(err).To(MatchError(ContainSubstring("timeoutSeconds must be between 1 and 3600")))
	})

	It("accepts the maximum timeoutSeconds", func() {
		timeoutSeconds := mcpserver.MaxWakeUpTimeoutSeconds
		client.EXPECT().GetWorkspace(42).Return(api.Workspace{Id: 42}, nil)
		client.EXPECT().WorkspaceStatus(42).Return(&api.WorkspaceStatus{IsRunning: false}, nil)
		client.EXPECT().StartWorkspace(42).Return(nil)
		client.EXPECT().WaitForWorkspaceRunning(mock.Anything, time.Hour).Return(nil).Once()

		_, err := mcpserver.WakeUpWorkspace(client, mcpserver.WakeUpWorkspaceArgs{WorkspaceId: 42, TimeoutSeconds: &timeoutSeconds})

		Expect(err).NotTo(HaveOccurred())
	})
})

var _ = Describe("exec_command errors", func() {
	It("points to wake_up_workspace when the workspace is not running", func() {
		execErr := errors.New("codesphere API returned error 400 (Bad Request): Workspace is not running")

		err := mcpserver.ExecCommandError(42, execErr)

		Expect(err).To(MatchError(ContainSubstring("call wake_up_workspace with workspaceId 42")))
		Expect(errors.Is(err, execErr)).To(BeTrue())
	})

	It("leaves other errors unchanged", func() {
		execErr := errors.New("codesphere API returned error 500 (Internal Server Error)")

		Expect(mcpserver.ExecCommandError(42, execErr)).To(BeIdenticalTo(execErr))
	})
})
