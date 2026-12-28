// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package api_test

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/stretchr/testify/mock"

	"github.com/codesphere-cloud/cs-go/v2/api"
	"github.com/codesphere-cloud/cs-go/v2/api/errors"
	"github.com/codesphere-cloud/cs-go/v2/api/openapi_client"
)

func mockTime() *api.MockTime {
	currentTime := time.Unix(1746190963, 0)
	m := api.NewMockTime(GinkgoT())
	m.EXPECT().Now().RunAndReturn(func() time.Time {
		return currentTime
	}).Maybe()
	m.EXPECT().Sleep(mock.Anything).Run(func(delay time.Duration) {
		currentTime = currentTime.Add(delay)
	}).Maybe()
	return m
}

func mockWorkspaceStatus(wsApiMock *openapi_client.MockWorkspacesAPI, workspaceId int, isRunning ...bool) {
	wsApiMock.EXPECT().WorkspacesGetWorkspaceStatus(mock.Anything, workspaceId).
		Return(openapi_client.ApiWorkspacesGetWorkspaceStatusRequest{ApiService: wsApiMock})
	for _, running := range isRunning {
		wsApiMock.EXPECT().WorkspacesGetWorkspaceStatusExecute(mock.Anything).Once().Return(&api.WorkspaceStatus{
			IsRunning: running,
		}, nil, nil)
	}
	mock.InOrder(wsApiMock.ExpectedCalls...)
}

var _ = Describe("Workspace", func() {
	var (
		ws        api.Workspace
		wsApiMock *openapi_client.MockWorkspacesAPI
		client    *api.Client
	)

	BeforeEach(func() {
		wsApiMock = openapi_client.NewMockWorkspacesAPI(GinkgoT())
		mockTime := mockTime()
		apis := openapi_client.APIClient{
			WorkspacesAPI: wsApiMock,
		}
		client = api.NewClientWithCustomDeps(context.TODO(), api.Configuration{}, &apis, mockTime)
	})

	Context("ListWorkspace", func() {
		It("lists workspaces", func() {
			expectedWorkspaces := []api.Workspace{
				{Id: 0, Name: "fakeForTeam0"},
				{Id: 1, Name: "fakeForTeam1"},
			}
			teamId := 42

			wsApiMock.EXPECT().WorkspacesListWorkspaces(mock.Anything, teamId).
				Return(openapi_client.ApiWorkspacesListWorkspacesRequest{ApiService: wsApiMock})
			wsApiMock.EXPECT().WorkspacesListWorkspacesExecute(mock.Anything).Return(expectedWorkspaces, nil, nil)
			workspaces, err := client.ListWorkspaces(teamId)

			Expect(err).NotTo(HaveOccurred())
			Expect(workspaces).To(Equal(expectedWorkspaces))
		})
	})

	Context("ListPreviewComments", func() {
		var expectedThreads []api.PreviewCommentThread

		// The path query parameter of a list request, or nil if it is not set.
		pathOf := func(request openapi_client.ApiWorkspacesListFrontendCommentsRequest) *string {
			path := reflect.ValueOf(request).FieldByName("path")
			if path.IsNil() {
				return nil
			}
			value := path.Elem().String()
			return &value
		}

		BeforeEach(func() {
			expectedThreads = []api.PreviewCommentThread{
				{Id: "8316ee2f-87f8-424e-b925-7382dc50d662", UserId: 7, Content: "Make this bigger"},
			}
			wsApiMock.EXPECT().WorkspacesListFrontendComments(mock.Anything, 42).
				Return(openapi_client.ApiWorkspacesListFrontendCommentsRequest{ApiService: wsApiMock})
		})

		It("lists all preview comments without a path filter", func() {
			wsApiMock.EXPECT().WorkspacesListFrontendCommentsExecute(
				mock.MatchedBy(func(r openapi_client.ApiWorkspacesListFrontendCommentsRequest) bool {
					return pathOf(r) == nil
				}),
			).Return(expectedThreads, nil, nil)

			threads, err := client.ListPreviewComments(42, "")

			Expect(err).NotTo(HaveOccurred())
			Expect(threads).To(Equal(expectedThreads))
		})

		It("passes the path filter to the API", func() {
			wsApiMock.EXPECT().WorkspacesListFrontendCommentsExecute(
				mock.MatchedBy(func(r openapi_client.ApiWorkspacesListFrontendCommentsRequest) bool {
					path := pathOf(r)
					return path != nil && *path == "/pricing"
				}),
			).Return(expectedThreads, nil, nil)

			threads, err := client.ListPreviewComments(42, "/pricing")

			Expect(err).NotTo(HaveOccurred())
			Expect(threads).To(Equal(expectedThreads))
		})

		It("returns the API error", func() {
			wsApiMock.EXPECT().WorkspacesListFrontendCommentsExecute(mock.Anything).
				Return(nil, nil, fmt.Errorf("api error"))

			_, err := client.ListPreviewComments(42, "")

			Expect(err).To(MatchError(ContainSubstring("api error")))
		})
	})

	Context("WaitForWorkspaceRunning", func() {

		BeforeEach(func() {
			ws = api.Workspace{
				Id: 0, Name: "fakeWorkspace",
			}
		})

		It("Success when already running", func() {
			mockWorkspaceStatus(wsApiMock, ws.Id, true)

			err := client.WaitForWorkspaceRunning(&ws, 1*time.Millisecond)
			Expect(err).NotTo(HaveOccurred())
		})

		It("Returns an error on timeout", func() {
			mockWorkspaceStatus(wsApiMock, ws.Id, false, false)
			err := client.WaitForWorkspaceRunning(&ws, 1*time.Second)

			Expect(err).To(BeAssignableToTypeOf(&errors.TimedOutError{}))
		})

		It("does not sleep past the timeout", func() {
			currentTime := time.Unix(1746190963, 0)
			var sleeps []time.Duration
			timeMock := api.NewMockTime(GinkgoT())
			timeMock.EXPECT().Now().RunAndReturn(func() time.Time { return currentTime })
			timeMock.EXPECT().Sleep(mock.Anything).Run(func(delay time.Duration) {
				sleeps = append(sleeps, delay)
				currentTime = currentTime.Add(delay)
			})
			client = api.NewClientWithCustomDeps(context.TODO(), api.Configuration{}, &openapi_client.APIClient{WorkspacesAPI: wsApiMock}, timeMock)
			mockWorkspaceStatus(wsApiMock, ws.Id, false, false)

			err := client.WaitForWorkspaceRunning(&ws, 1*time.Second)

			Expect(err).To(BeAssignableToTypeOf(&errors.TimedOutError{}))
			Expect(sleeps).To(Equal([]time.Duration{1 * time.Second}))
		})

		It("returns the last status error once the timeout has passed", func() {
			wsApiMock.EXPECT().WorkspacesGetWorkspaceStatus(mock.Anything, ws.Id).
				Return(openapi_client.ApiWorkspacesGetWorkspaceStatusRequest{ApiService: wsApiMock})
			wsApiMock.EXPECT().WorkspacesGetWorkspaceStatusExecute(mock.Anything).
				Return(nil, nil, fmt.Errorf("status unavailable")).Times(2)

			err := client.WaitForWorkspaceRunning(&ws, 1*time.Second)

			Expect(err).To(MatchError(ContainSubstring("status unavailable")))
		})

		It("Success on retry", func() {
			mockWorkspaceStatus(wsApiMock, ws.Id, false, true)
			err := client.WaitForWorkspaceRunning(&ws, 1*time.Second)

			Expect(err).NotTo(HaveOccurred())
		})
	})
	Context("StartWorkspace", func() {
		It("calls the start endpoint for the workspace", func() {
			wsApiMock.EXPECT().WorkspacesStartWorkspace(mock.Anything, 42).
				Return(openapi_client.ApiWorkspacesStartWorkspaceRequest{ApiService: wsApiMock}).Once()
			wsApiMock.EXPECT().WorkspacesStartWorkspaceExecute(mock.Anything).Return(nil, nil).Once()

			Expect(client.StartWorkspace(42)).To(Succeed())
		})

		It("returns the API error of the start endpoint", func() {
			wsApiMock.EXPECT().WorkspacesStartWorkspace(mock.Anything, 42).
				Return(openapi_client.ApiWorkspacesStartWorkspaceRequest{ApiService: wsApiMock}).Once()
			wsApiMock.EXPECT().WorkspacesStartWorkspaceExecute(mock.Anything).
				Return(&http.Response{StatusCode: http.StatusInternalServerError}, fmt.Errorf("internal error")).Once()

			err := client.StartWorkspace(42)

			Expect(err).To(MatchError(ContainSubstring("unexpected error 500")))
			Expect(err).To(MatchError(ContainSubstring("internal error")))
		})
	})

	Context("GitPull", func() {
		// Whether the body of a pull request states both options, with the given
		// values. An option that the body leaves out does not count as false.
		carries := func(request any, opts api.GitPullOptions) bool {
			body := reflect.ValueOf(request).FieldByName("workspacesGitPull2Request")
			if body.IsNil() {
				return false
			}
			states := func(name string, value bool) bool {
				option := body.Elem().FieldByName(name)
				return !option.IsNil() && option.Elem().Bool() == value
			}
			return states("RecurseSubmodules", opts.RecurseSubmodules) && states("SkipLfs", opts.SkipLfs)
		}

		It("sends request to pull without remote and origin", func() {
			wsApiMock.EXPECT().WorkspacesGitPull(mock.Anything, ws.Id).
				Return(openapi_client.ApiWorkspacesGitPullRequest{
					ApiService: wsApiMock,
				})
			wsApiMock.EXPECT().WorkspacesGitPullExecute(mock.Anything).Return(nil, nil)

			err := client.GitPull(ws.Id, "", "", api.GitPullOptions{})

			Expect(err).NotTo(HaveOccurred())
		})

		It("sends request to pull with remote and origin when specified", func() {
			wsApiMock.EXPECT().WorkspacesGitPull2(mock.Anything, ws.Id, "origin", "my-branch").
				Return(openapi_client.ApiWorkspacesGitPull2Request{
					ApiService: wsApiMock,
				})
			wsApiMock.EXPECT().WorkspacesGitPull2Execute(mock.Anything).Return(nil, nil)

			err := client.GitPull(ws.Id, "origin", "my-branch", api.GitPullOptions{})

			Expect(err).NotTo(HaveOccurred())
		})

		It("sends a body with both options off when none is set", func() {
			wsApiMock.EXPECT().WorkspacesGitPull(mock.Anything, ws.Id).
				Return(openapi_client.ApiWorkspacesGitPullRequest{
					ApiService: wsApiMock,
				})
			wsApiMock.EXPECT().WorkspacesGitPullExecute(mock.MatchedBy(func(r openapi_client.ApiWorkspacesGitPullRequest) bool {
				return carries(r, api.GitPullOptions{})
			})).Return(nil, nil)

			err := client.GitPull(ws.Id, "", "", api.GitPullOptions{})

			Expect(err).NotTo(HaveOccurred())
		})

		It("sends the submodule and Git LFS options", func() {
			opts := api.GitPullOptions{RecurseSubmodules: true, SkipLfs: true}
			wsApiMock.EXPECT().WorkspacesGitPull(mock.Anything, ws.Id).
				Return(openapi_client.ApiWorkspacesGitPullRequest{
					ApiService: wsApiMock,
				})
			wsApiMock.EXPECT().WorkspacesGitPullExecute(mock.MatchedBy(func(r openapi_client.ApiWorkspacesGitPullRequest) bool {
				return carries(r, opts)
			})).Return(nil, nil)

			err := client.GitPull(ws.Id, "", "", opts)

			Expect(err).NotTo(HaveOccurred())
		})

		It("sends the options when remote and branch are specified", func() {
			opts := api.GitPullOptions{RecurseSubmodules: true}
			wsApiMock.EXPECT().WorkspacesGitPull2(mock.Anything, ws.Id, "origin", "my-branch").
				Return(openapi_client.ApiWorkspacesGitPull2Request{
					ApiService: wsApiMock,
				})
			wsApiMock.EXPECT().WorkspacesGitPull2Execute(mock.MatchedBy(func(r openapi_client.ApiWorkspacesGitPull2Request) bool {
				return carries(r, opts)
			})).Return(nil, nil)

			err := client.GitPull(ws.Id, "origin", "my-branch", opts)

			Expect(err).NotTo(HaveOccurred())
		})
	})

	Context("DeployWorkspace", func() {
		Context("when CreateWorkspace succeeds immediately", func() {
			BeforeEach(func() {
				mockWorkspaceStatus(wsApiMock, ws.Id, true)
				wsApiMock.EXPECT().WorkspacesCreateWorkspace(mock.Anything).
					Return(openapi_client.ApiWorkspacesCreateWorkspaceRequest{ApiService: wsApiMock})
				wsApiMock.EXPECT().WorkspacesCreateWorkspaceExecute(mock.Anything).Return(&ws, nil, nil)
			})

			It("Returns workspace on success", func() {
				newWs, err := client.DeployWorkspace(
					api.DeployWorkspaceArgs{Timeout: 1 * time.Millisecond},
				)

				Expect(err).NotTo(HaveOccurred())
				Expect(newWs.Name).To(Equal(ws.Name))
			})

			It("Calls SetEnvVar endpoint when env vars are set", func() {
				wsApiMock.EXPECT().WorkspacesSetEnvVar(mock.Anything, 0).
					Return(openapi_client.ApiWorkspacesSetEnvVarRequest{ApiService: wsApiMock})
				wsApiMock.EXPECT().WorkspacesSetEnvVarExecute(mock.Anything).Return(nil, nil).Once()

				newWs, err := client.DeployWorkspace(
					api.DeployWorkspaceArgs{
						Timeout: 1 * time.Millisecond,
						EnvVars: map[string]string{
							"foo":  "bar",
							"some": "thing",
						},
					},
				)

				Expect(err).NotTo(HaveOccurred())
				Expect(newWs.Name).To(Equal(ws.Name))
			})

			It("Does not call SetEnvVar when env vars are empty", func() {
				newWs, err := client.DeployWorkspace(
					api.DeployWorkspaceArgs{
						Timeout: 1 * time.Millisecond,
						EnvVars: map[string]string{},
					},
				)

				Expect(err).NotTo(HaveOccurred())
				Expect(newWs.Name).To(Equal(ws.Name))
			})
		})

		Context("retry logic", func() {
			retryableErr := fmt.Errorf("codesphere API returned error 502 (Bad Gateway): temporarily unavailable")
			nonRetryableErr := fmt.Errorf("codesphere API returned error 400 (Bad Request): invalid input")

			It("Retries on retryable error and succeeds", func() {
				mockWorkspaceStatus(wsApiMock, ws.Id, true)
				wsApiMock.EXPECT().WorkspacesCreateWorkspace(mock.Anything).
					Return(openapi_client.ApiWorkspacesCreateWorkspaceRequest{ApiService: wsApiMock})
				wsApiMock.EXPECT().WorkspacesCreateWorkspaceExecute(mock.Anything).Return(nil, nil, retryableErr).Once()
				wsApiMock.EXPECT().WorkspacesCreateWorkspaceExecute(mock.Anything).Return(&ws, nil, nil).Once()

				newWs, err := client.DeployWorkspace(
					api.DeployWorkspaceArgs{Timeout: 1 * time.Millisecond},
				)

				Expect(err).NotTo(HaveOccurred())
				Expect(newWs.Name).To(Equal(ws.Name))
			})

			It("Fails immediately on non-retryable error", func() {
				wsApiMock.EXPECT().WorkspacesCreateWorkspace(mock.Anything).
					Return(openapi_client.ApiWorkspacesCreateWorkspaceRequest{ApiService: wsApiMock})
				wsApiMock.EXPECT().WorkspacesCreateWorkspaceExecute(mock.Anything).Return(nil, nil, nonRetryableErr).Once()

				newWs, err := client.DeployWorkspace(
					api.DeployWorkspaceArgs{Timeout: 1 * time.Millisecond},
				)

				Expect(err).To(HaveOccurred())
				Expect(err).To(MatchError(ContainSubstring("error 400")))
				Expect(newWs).To(BeNil())
			})

			It("Returns error after all retries exhausted", func() {
				wsApiMock.EXPECT().WorkspacesCreateWorkspace(mock.Anything).
					Return(openapi_client.ApiWorkspacesCreateWorkspaceRequest{ApiService: wsApiMock})
				wsApiMock.EXPECT().WorkspacesCreateWorkspaceExecute(mock.Anything).Return(nil, nil, retryableErr).Times(5)

				newWs, err := client.DeployWorkspace(
					api.DeployWorkspaceArgs{Timeout: 1 * time.Millisecond},
				)

				Expect(err).To(HaveOccurred())
				Expect(err).To(MatchError(ContainSubstring("error 502")))
				Expect(newWs).To(BeNil())
			})
		})

		Context("when WaitForWorkspaceRunning times out", func() {
			It("Returns workspace and timeout error", func() {
				mockWorkspaceStatus(wsApiMock, ws.Id, false, false)
				wsApiMock.EXPECT().WorkspacesCreateWorkspace(mock.Anything).
					Return(openapi_client.ApiWorkspacesCreateWorkspaceRequest{ApiService: wsApiMock})
				wsApiMock.EXPECT().WorkspacesCreateWorkspaceExecute(mock.Anything).Return(&ws, nil, nil)

				newWs, err := client.DeployWorkspace(
					api.DeployWorkspaceArgs{Timeout: 1 * time.Second},
				)

				Expect(err).To(BeAssignableToTypeOf(&errors.TimedOutError{}))
				Expect(newWs).NotTo(BeNil())
				Expect(newWs.Name).To(Equal(ws.Name))
			})
		})

		Context("when SetEnvVarOnWorkspace fails", func() {
			It("Returns workspace and error", func() {
				mockWorkspaceStatus(wsApiMock, ws.Id, true)
				wsApiMock.EXPECT().WorkspacesCreateWorkspace(mock.Anything).
					Return(openapi_client.ApiWorkspacesCreateWorkspaceRequest{ApiService: wsApiMock})
				wsApiMock.EXPECT().WorkspacesCreateWorkspaceExecute(mock.Anything).Return(&ws, nil, nil)

				envErr := fmt.Errorf("codesphere API returned error 500 (Internal Server Error): failed to set env")
				wsApiMock.EXPECT().WorkspacesSetEnvVar(mock.Anything, 0).
					Return(openapi_client.ApiWorkspacesSetEnvVarRequest{ApiService: wsApiMock})
				wsApiMock.EXPECT().WorkspacesSetEnvVarExecute(mock.Anything).Return(nil, envErr).Once()

				newWs, err := client.DeployWorkspace(
					api.DeployWorkspaceArgs{
						Timeout: 1 * time.Millisecond,
						EnvVars: map[string]string{"key": "val"},
					},
				)

				Expect(err).To(HaveOccurred())
				Expect(err).To(MatchError(ContainSubstring("error 500")))
				Expect(newWs).NotTo(BeNil())
				Expect(newWs.Name).To(Equal(ws.Name))
			})
		})
	})
})
