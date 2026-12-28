// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package cs_test

import (
	"errors"
	"time"

	"github.com/codesphere-cloud/cs-go/v2/api"
	"github.com/codesphere-cloud/cs-go/v2/pkg/cs"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/stretchr/testify/mock"
)

var _ = Describe("WakeUpWorkspaceWithResult", func() {
	var client *cs.MockClient

	BeforeEach(func() {
		client = cs.NewMockClient(GinkgoT())
	})

	It("returns an already running workspace without starting it", func() {
		workspace := api.Workspace{Id: 42, Name: "running"}
		client.EXPECT().GetWorkspace(42).Return(workspace, nil)
		client.EXPECT().WorkspaceStatus(42).Return(&api.WorkspaceStatus{IsRunning: true}, nil)

		result, err := cs.WakeUpWorkspaceWithResult(client, 42, time.Minute)

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Workspace).To(Equal(&workspace))
		Expect(result.AlreadyRunning).To(BeTrue())
	})

	It("starts a stopped workspace once and then waits until it is running", func() {
		workspace := api.Workspace{Id: 42, Name: "stopped", Replicas: 3}
		started := false
		client.EXPECT().GetWorkspace(42).Return(workspace, nil)
		client.EXPECT().WorkspaceStatus(42).Return(&api.WorkspaceStatus{IsRunning: false}, nil)
		client.EXPECT().StartWorkspace(42).Run(func(int) {
			started = true
		}).Return(nil).Once()
		client.EXPECT().WaitForWorkspaceRunning(mock.Anything, time.Minute).Run(func(value *api.Workspace, _ time.Duration) {
			Expect(started).To(BeTrue())
			Expect(value).To(Equal(&workspace))
		}).Return(nil).Once()

		result, err := cs.WakeUpWorkspaceWithResult(client, 42, time.Minute)

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Workspace).To(Equal(&workspace))
		Expect(result.AlreadyRunning).To(BeFalse())
	})

	It("wraps a start error with context", func() {
		workspace := api.Workspace{Id: 42}
		startErr := errors.New("codesphere API returned error 500 (Internal Server Error)")
		client.EXPECT().GetWorkspace(42).Return(workspace, nil)
		client.EXPECT().WorkspaceStatus(42).Return(&api.WorkspaceStatus{IsRunning: false}, nil)
		client.EXPECT().StartWorkspace(42).Return(startErr).Once()

		result, err := cs.WakeUpWorkspaceWithResult(client, 42, time.Minute)

		Expect(result).To(BeNil())
		Expect(err).To(MatchError(ContainSubstring("failed to start workspace")))
		Expect(errors.Is(err, startErr)).To(BeTrue())
	})

	It("does not fall back to scaling when the start endpoint answers 404", func() {
		workspace := api.Workspace{Id: 42}
		startErr := errors.New("codesphere API returned error 404 (Not Found)")
		client.EXPECT().GetWorkspace(42).Return(workspace, nil)
		client.EXPECT().WorkspaceStatus(42).Return(&api.WorkspaceStatus{IsRunning: false}, nil)
		client.EXPECT().StartWorkspace(42).Return(startErr).Once()

		result, err := cs.WakeUpWorkspaceWithResult(client, 42, time.Minute)

		Expect(result).To(BeNil())
		Expect(errors.Is(err, startErr)).To(BeTrue())
	})

	It("does not fall back to scaling when the start endpoint answers 405", func() {
		workspace := api.Workspace{Id: 42}
		startErr := errors.New("unexpected error 405 at URL /workspaces/42/start")
		client.EXPECT().GetWorkspace(42).Return(workspace, nil)
		client.EXPECT().WorkspaceStatus(42).Return(&api.WorkspaceStatus{IsRunning: false}, nil)
		client.EXPECT().StartWorkspace(42).Return(startErr).Once()

		result, err := cs.WakeUpWorkspaceWithResult(client, 42, time.Minute)

		Expect(result).To(BeNil())
		Expect(errors.Is(err, startErr)).To(BeTrue())
	})

	It("wraps a get workspace error", func() {
		getErr := errors.New("not found")
		client.EXPECT().GetWorkspace(42).Return(api.Workspace{}, getErr)

		result, err := cs.WakeUpWorkspaceWithResult(client, 42, time.Minute)

		Expect(result).To(BeNil())
		Expect(err).To(MatchError(ContainSubstring("failed to get workspace")))
		Expect(errors.Is(err, getErr)).To(BeTrue())
	})

	It("wraps a workspace status error", func() {
		workspace := api.Workspace{Id: 42}
		statusErr := errors.New("status unavailable")
		client.EXPECT().GetWorkspace(42).Return(workspace, nil)
		client.EXPECT().WorkspaceStatus(42).Return(nil, statusErr)

		result, err := cs.WakeUpWorkspaceWithResult(client, 42, time.Minute)

		Expect(result).To(BeNil())
		Expect(err).To(MatchError(ContainSubstring("failed to get workspace status")))
		Expect(errors.Is(err, statusErr)).To(BeTrue())
	})

	It("wraps a wait error", func() {
		workspace := api.Workspace{Id: 42}
		waitErr := errors.New("timed out")
		client.EXPECT().GetWorkspace(42).Return(workspace, nil)
		client.EXPECT().WorkspaceStatus(42).Return(&api.WorkspaceStatus{IsRunning: false}, nil)
		client.EXPECT().StartWorkspace(42).Return(nil)
		client.EXPECT().WaitForWorkspaceRunning(mock.Anything, time.Minute).Return(waitErr)

		result, err := cs.WakeUpWorkspaceWithResult(client, 42, time.Minute)

		Expect(result).To(BeNil())
		Expect(err).To(MatchError(ContainSubstring("workspace did not become running")))
		Expect(errors.Is(err, waitErr)).To(BeTrue())
	})
})

var _ = Describe("WakeUpWorkspace", func() {
	var client *cs.MockClient

	BeforeEach(func() {
		client = cs.NewMockClient(GinkgoT())
	})

	It("returns an already running workspace", func() {
		workspace := api.Workspace{Id: 42, Name: "running"}
		client.EXPECT().GetWorkspace(42).Return(workspace, nil)
		client.EXPECT().WorkspaceStatus(42).Return(&api.WorkspaceStatus{IsRunning: true}, nil)

		result, err := cs.WakeUpWorkspace(client, 42, time.Minute)

		Expect(err).NotTo(HaveOccurred())
		Expect(result).To(Equal(&workspace))
	})

	It("returns the workspace after starting it", func() {
		workspace := api.Workspace{Id: 42, Name: "stopped"}
		client.EXPECT().GetWorkspace(42).Return(workspace, nil)
		client.EXPECT().WorkspaceStatus(42).Return(&api.WorkspaceStatus{IsRunning: false}, nil)
		client.EXPECT().StartWorkspace(42).Return(nil).Once()
		client.EXPECT().WaitForWorkspaceRunning(mock.Anything, time.Minute).Return(nil).Once()

		result, err := cs.WakeUpWorkspace(client, 42, time.Minute)

		Expect(err).NotTo(HaveOccurred())
		Expect(result).To(Equal(&workspace))
	})

	It("returns the error of a failed start", func() {
		startErr := errors.New("start failed")
		client.EXPECT().GetWorkspace(42).Return(api.Workspace{Id: 42}, nil)
		client.EXPECT().WorkspaceStatus(42).Return(&api.WorkspaceStatus{IsRunning: false}, nil)
		client.EXPECT().StartWorkspace(42).Return(startErr)

		result, err := cs.WakeUpWorkspace(client, 42, time.Minute)

		Expect(result).To(BeNil())
		Expect(err).To(MatchError(ContainSubstring("failed to start workspace")))
		Expect(errors.Is(err, startErr)).To(BeTrue())
	})
})
