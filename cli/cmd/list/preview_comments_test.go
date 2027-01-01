// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package list_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"time"

	"github.com/codesphere-cloud/cs-go/v2/api"
	"github.com/codesphere-cloud/cs-go/v2/api/openapi_client"
	"github.com/codesphere-cloud/cs-go/v2/cli/cmd"
	listcmd "github.com/codesphere-cloud/cs-go/v2/cli/cmd/list"
	shared "github.com/codesphere-cloud/cs-go/v2/cli/cmd/shared"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/spf13/cobra"
)

var _ = Describe("ListPreviewComments", func() {
	var (
		mockEnv    *cmd.MockEnv
		mockClient *cmd.MockClient
		globalOpts *cmd.GlobalOptions
		l          *listcmd.ListPreviewCommentsCmd
		wsId       int
		threads    []api.PreviewCommentThread
	)

	BeforeEach(func() {
		mockClient = cmd.NewMockClient(GinkgoT())
		mockEnv = cmd.NewMockEnv(GinkgoT())
		wsId = 42
		globalOpts = &cmd.GlobalOptions{
			Env:         mockEnv,
			WorkspaceId: wsId,
		}
		l = &listcmd.ListPreviewCommentsCmd{
			Opts: &listcmd.ListOptions{
				RootOptions: globalOpts,
			},
			ClientFactory: func(opts shared.RootOptions) (cmd.Client, error) {
				return mockClient, nil
			},
		}
		createdAt := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
		threads = []api.PreviewCommentThread{
			{
				Id:        "8316ee2f-87f8-424e-b925-7382dc50d662",
				UserId:    7,
				Content:   "Make this button bigger",
				CreatedAt: createdAt,
				Anchor: openapi_client.WorkspacesListFrontendComments200ResponseInnerAnchor{
					Path: "/pricing", Selector: "#buy", RelativeX: 0.5, RelativeY: 0.25,
				},
				Replies: []openapi_client.WorkspacesListFrontendComments200ResponseInnerRepliesInner{
					{Id: "9a1b2c3d-87f8-424e-b925-7382dc50d662", UserId: 8, Content: "Done", CreatedAt: createdAt},
				},
				Resolution: &openapi_client.WorkspacesListFrontendComments200ResponseInnerResolution{
					ResolvedBy: 8, ResolvedAt: createdAt,
				},
			},
		}
	})

	AfterEach(func() {
		mockEnv.AssertExpectations(GinkgoT())
		mockClient.AssertExpectations(GinkgoT())
	})

	captureOutput := func(run func()) string {
		GinkgoHelper()
		original := os.Stdout
		reader, writer, err := os.Pipe()
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(reader.Close)
		DeferCleanup(func() {
			os.Stdout = original
			_ = writer.Close()
		})
		os.Stdout = writer
		run()
		Expect(writer.Close()).To(Succeed())
		os.Stdout = original
		output, err := io.ReadAll(reader)
		Expect(err).NotTo(HaveOccurred())
		return string(output)
	}

	Context("ListPreviewComments", func() {
		It("renders the threads as a table", func() {
			mockClient.EXPECT().ListPreviewComments(wsId, "").Return(threads, nil).Once()

			output := captureOutput(func() {
				result, err := l.ListPreviewComments(mockClient, wsId)
				Expect(err).NotTo(HaveOccurred())
				Expect(result).To(Equal(threads))
			})

			Expect(output).To(ContainSubstring("8316ee2f-87f8-424e-b925-7382dc50d662"))
			Expect(output).To(ContainSubstring("/pricing"))
			Expect(output).To(ContainSubstring("Make this button bigger"))
			Expect(output).To(ContainSubstring("2026-01-01 12:00"))
		})

		It("renders the threads as JSON", func() {
			l.Opts.OutputFormat = shared.OutputFormatJSON
			mockClient.EXPECT().ListPreviewComments(wsId, "").Return(threads, nil).Once()

			output := captureOutput(func() {
				_, err := l.ListPreviewComments(mockClient, wsId)
				Expect(err).NotTo(HaveOccurred())
			})

			var decoded []api.PreviewCommentThread
			Expect(json.Unmarshal([]byte(output), &decoded)).To(Succeed())
			Expect(decoded).To(Equal(threads))
		})

		It("renders the threads as YAML", func() {
			l.Opts.OutputFormat = shared.OutputFormatYAML
			mockClient.EXPECT().ListPreviewComments(wsId, "").Return(threads, nil).Once()

			output := captureOutput(func() {
				_, err := l.ListPreviewComments(mockClient, wsId)
				Expect(err).NotTo(HaveOccurred())
			})

			Expect(output).To(ContainSubstring("Make this button bigger"))
			Expect(output).To(ContainSubstring("/pricing"))
		})

		It("shows only the first line of long comments in the table", func() {
			threads[0].Content = "First line\nSecond line"
			threads = append(threads, api.PreviewCommentThread{Id: "long", Content: strings.Repeat("a", 100)})
			mockClient.EXPECT().ListPreviewComments(wsId, "").Return(threads, nil).Once()

			output := captureOutput(func() {
				_, err := l.ListPreviewComments(mockClient, wsId)
				Expect(err).NotTo(HaveOccurred())
			})

			Expect(output).To(ContainSubstring("First line ..."))
			Expect(output).NotTo(ContainSubstring("Second line"))
			Expect(output).To(ContainSubstring(strings.Repeat("a", 57) + "..."))
			Expect(output).NotTo(ContainSubstring(strings.Repeat("a", 58)))
		})

		It("prints an empty JSON array when there are no threads", func() {
			l.Opts.OutputFormat = shared.OutputFormatJSON
			mockClient.EXPECT().ListPreviewComments(wsId, "").Return(nil, nil).Once()

			output := captureOutput(func() {
				_, err := l.ListPreviewComments(mockClient, wsId)
				Expect(err).NotTo(HaveOccurred())
			})

			Expect(strings.TrimSpace(output)).To(Equal("[]"))
		})

		It("passes the path filter to the API", func() {
			l.Path = "/pricing"
			l.Opts.OutputFormat = shared.OutputFormatJSON
			mockClient.EXPECT().ListPreviewComments(wsId, "/pricing").Return([]api.PreviewCommentThread{}, nil).Once()

			captureOutput(func() {
				_, err := l.ListPreviewComments(mockClient, wsId)
				Expect(err).NotTo(HaveOccurred())
			})
		})

		It("returns an error when the API call fails", func() {
			mockClient.EXPECT().ListPreviewComments(wsId, "").Return(nil, errors.New("api error")).Once()

			_, err := l.ListPreviewComments(mockClient, wsId)
			Expect(err).To(MatchError("failed to list preview comments: api error"))
		})
	})

	Context("RunE", func() {
		It("lists the preview comments of the workspace", func() {
			l.Opts.OutputFormat = shared.OutputFormatJSON
			mockClient.EXPECT().ListPreviewComments(wsId, "").Return([]api.PreviewCommentThread{}, nil).Once()

			captureOutput(func() {
				Expect(l.RunE(nil, nil)).To(Succeed())
			})
		})

		It("fails when client creation fails", func() {
			l.ClientFactory = func(opts shared.RootOptions) (cmd.Client, error) {
				return nil, errors.New("client init failed")
			}

			Expect(l.RunE(nil, nil)).To(MatchError("failed to create Codesphere client: client init failed"))
		})

		It("prefers the -w flag over the global workspace option", func() {
			l.WorkspaceId = 7
			l.Opts.OutputFormat = shared.OutputFormatJSON
			mockClient.EXPECT().ListPreviewComments(7, "").Return([]api.PreviewCommentThread{}, nil).Once()

			captureOutput(func() {
				Expect(l.RunE(nil, nil)).To(Succeed())
			})
		})

		It("fails when the workspace ID is not set", func() {
			globalOpts.WorkspaceId = -1
			mockEnv.EXPECT().GetWorkspaceId().Return(-1, nil).Once()

			Expect(l.RunE(nil, nil)).To(MatchError(ContainSubstring("workspace ID not set")))
		})
	})

	It("registers the command with its flag", func() {
		parent := &cobra.Command{Use: "list"}
		listcmd.AddListPreviewCommentsCmd(parent, &listcmd.ListOptions{RootOptions: globalOpts})

		c, _, err := parent.Find([]string{"preview-comments"})
		Expect(err).NotTo(HaveOccurred())
		Expect(c.Use).To(Equal("preview-comments"))
		Expect(c.Aliases).To(ContainElement("frontend-comments"))
		Expect(c.RunE).NotTo(BeNil())
		Expect(c.Flags().Lookup("path")).NotTo(BeNil())
	})

	Context("flags inherited from the root command", func() {
		runRoot := func(args ...string) (string, error) {
			GinkgoHelper()
			root := cmd.GetRootCmd()
			out := &bytes.Buffer{}
			root.SetOut(out)
			root.SetErr(out)
			root.SetArgs(append([]string{"list", "preview-comments"}, args...))
			err := root.Execute()
			return out.String(), err
		}

		It("rejects the legacy --team flag", func() {
			_, err := runRoot("-w", "1", "--team", "5")
			Expect(err).To(MatchError(ContainSubstring("not supported by this command")))
		})

		It("rejects the legacy -t shorthand", func() {
			_, err := runRoot("-w", "1", "-t", "5")
			Expect(err).To(MatchError(ContainSubstring("not supported by this command")))
		})

		It("rejects --resource-group", func() {
			_, err := runRoot("-w", "1", "-G", "5")
			Expect(err).To(MatchError(ContainSubstring("not supported by this command")))
		})

		It("rejects --org", func() {
			_, err := runRoot("-w", "1", "-g", "8316ee2f-87f8-424e-b925-7382dc50d662")
			Expect(err).To(MatchError(ContainSubstring("not supported by this command")))
		})

		It("leaves unused root flags and the -1 default out of the help", func() {
			help, err := runRoot("--help")
			Expect(err).NotTo(HaveOccurred())

			Expect(help).To(ContainSubstring("Workspace ID (can also be CS_WORKSPACE_ID)"))
			Expect(help).NotTo(ContainSubstring("resource-group"))
			Expect(help).NotTo(ContainSubstring("--team"))
			Expect(help).NotTo(ContainSubstring("--org"))
			Expect(help).NotTo(ContainSubstring("default -1"))
		})
	})
})
