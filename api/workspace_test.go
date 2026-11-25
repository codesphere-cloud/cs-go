// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package api_test

import (
	"context"
	"fmt"
	"reflect"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/stretchr/testify/mock"

	"github.com/codesphere-cloud/cs-go/api"
	"github.com/codesphere-cloud/cs-go/api/errors"
	"github.com/codesphere-cloud/cs-go/api/openapi_client"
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
		client = api.NewClientWithCustomDeps(api.Configuration{}, &apis, mockTime)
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
			workspaces, err := client.ListWorkspaces(context.Background(), teamId)

			Expect(err).NotTo(HaveOccurred())
			Expect(workspaces).To(Equal(expectedWorkspaces))
		})
	})

	Context("context propagation", func() {
		type ctxKey struct{}

		It("passes the caller context with the API token to the generated client", func() {
			apis := openapi_client.APIClient{WorkspacesAPI: wsApiMock}
			client = api.NewClientWithCustomDeps(api.Configuration{Token: "secret-token"}, &apis, mockTime())
			ctx := context.WithValue(context.Background(), ctxKey{}, "caller")

			wsApiMock.EXPECT().WorkspacesDeleteWorkspace(mock.MatchedBy(func(got context.Context) bool {
				return got.Value(ctxKey{}) == "caller" &&
					got.Value(openapi_client.ContextAccessToken) == "secret-token"
			}), 42).Return(openapi_client.ApiWorkspacesDeleteWorkspaceRequest{ApiService: wsApiMock})
			wsApiMock.EXPECT().WorkspacesDeleteWorkspaceExecute(mock.Anything).Return(nil, nil)

			Expect(client.DeleteWorkspace(ctx, 42)).To(Succeed())
		})

		It("propagates cancellation of the caller context to the generated client", func() {
			ctx, cancel := context.WithCancel(context.Background())
			cancel()

			wsApiMock.EXPECT().WorkspacesDeleteWorkspace(mock.MatchedBy(func(got context.Context) bool {
				return got.Err() == context.Canceled
			}), 42).Return(openapi_client.ApiWorkspacesDeleteWorkspaceRequest{ApiService: wsApiMock})
			wsApiMock.EXPECT().WorkspacesDeleteWorkspaceExecute(mock.Anything).Return(nil, context.Canceled)

			Expect(client.DeleteWorkspace(ctx, 42)).To(MatchError(context.Canceled))
		})

		It("stops waiting for a workspace once the context is cancelled", func() {
			ctx, cancel := context.WithCancel(context.Background())
			cancel()

			err := client.WaitForWorkspaceRunning(ctx, &api.Workspace{Id: 42}, time.Minute)

			Expect(err).To(MatchError(context.Canceled))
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

			err := client.WaitForWorkspaceRunning(context.Background(), &ws, 1*time.Millisecond)
			Expect(err).NotTo(HaveOccurred())
		})

		It("Returns an error on timeout", func() {
			mockWorkspaceStatus(wsApiMock, ws.Id, false, false)
			err := client.WaitForWorkspaceRunning(context.Background(), &ws, 1*time.Second)

			Expect(err).To(BeAssignableToTypeOf(&errors.TimedOutError{}))
		})

		It("Success on retry", func() {
			mockWorkspaceStatus(wsApiMock, ws.Id, false, true)
			err := client.WaitForWorkspaceRunning(context.Background(), &ws, 1*time.Second)

			Expect(err).NotTo(HaveOccurred())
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

			err := client.GitPull(context.Background(), ws.Id, "", "", api.GitPullOptions{})

			Expect(err).NotTo(HaveOccurred())
		})

		It("sends request to pull with remote and origin when specified", func() {
			wsApiMock.EXPECT().WorkspacesGitPull2(mock.Anything, ws.Id, "origin", "my-branch").
				Return(openapi_client.ApiWorkspacesGitPull2Request{
					ApiService: wsApiMock,
				})
			wsApiMock.EXPECT().WorkspacesGitPull2Execute(mock.Anything).Return(nil, nil)

			err := client.GitPull(context.Background(), ws.Id, "origin", "my-branch", api.GitPullOptions{})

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

			err := client.GitPull(context.Background(), ws.Id, "", "", api.GitPullOptions{})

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

			err := client.GitPull(context.Background(), ws.Id, "", "", opts)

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

			err := client.GitPull(context.Background(), ws.Id, "origin", "my-branch", opts)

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
				newWs, err := client.DeployWorkspace(context.Background(),
					api.DeployWorkspaceArgs{Timeout: 1 * time.Millisecond},
				)

				Expect(err).NotTo(HaveOccurred())
				Expect(newWs.Name).To(Equal(ws.Name))
			})

			It("Calls SetEnvVar endpoint when env vars are set", func() {
				wsApiMock.EXPECT().WorkspacesSetEnvVar(mock.Anything, 0).
					Return(openapi_client.ApiWorkspacesSetEnvVarRequest{ApiService: wsApiMock})
				wsApiMock.EXPECT().WorkspacesSetEnvVarExecute(mock.Anything).Return(nil, nil).Once()

				newWs, err := client.DeployWorkspace(context.Background(),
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
				newWs, err := client.DeployWorkspace(context.Background(),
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

				newWs, err := client.DeployWorkspace(context.Background(),
					api.DeployWorkspaceArgs{Timeout: 1 * time.Millisecond},
				)

				Expect(err).NotTo(HaveOccurred())
				Expect(newWs.Name).To(Equal(ws.Name))
			})

			It("Fails immediately on non-retryable error", func() {
				wsApiMock.EXPECT().WorkspacesCreateWorkspace(mock.Anything).
					Return(openapi_client.ApiWorkspacesCreateWorkspaceRequest{ApiService: wsApiMock})
				wsApiMock.EXPECT().WorkspacesCreateWorkspaceExecute(mock.Anything).Return(nil, nil, nonRetryableErr).Once()

				newWs, err := client.DeployWorkspace(context.Background(),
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

				newWs, err := client.DeployWorkspace(context.Background(),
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

				newWs, err := client.DeployWorkspace(context.Background(),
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

				newWs, err := client.DeployWorkspace(context.Background(),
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
