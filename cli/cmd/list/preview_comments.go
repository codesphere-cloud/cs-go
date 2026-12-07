// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package list

import (
	"fmt"
	"strings"

	"github.com/codesphere-cloud/cs-go/api"
	shared "github.com/codesphere-cloud/cs-go/cli/cmd/shared"
	"github.com/codesphere-cloud/cs-go/pkg/io"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
)

type ListPreviewCommentsCmd struct {
	cmd           *cobra.Command
	Opts          *ListOptions
	Path          string
	ClientFactory func(shared.RootOptions) (shared.Client, error)
}

func AddListPreviewCommentsCmd(p *cobra.Command, opts *ListOptions) {
	l := ListPreviewCommentsCmd{
		cmd: &cobra.Command{
			Use:     "preview-comments",
			Aliases: []string{"frontend-comments"},
			Short:   "List preview comments of a workspace",
			Long: io.Long(`List the comment threads on the deployed frontend (preview) of a workspace,
				oldest first, with their replies and resolution.

				The table shows the first line of each comment. Use -o json or -o yaml
				for the full text and the replies.

				Needs the preview comments feature on the Codesphere instance. Where it is
				off, the API answers with 404.`),
			Example: io.FormatExampleCommands("list preview-comments", []io.Example{
				{Cmd: "-w <workspaceId>", Desc: "List all preview comments of a workspace"},
				{Cmd: "-w <workspaceId> --path /pricing", Desc: "List the preview comments on one page"},
				{Cmd: "-w <workspaceId> -o json", Desc: "List preview comments with their replies in JSON format"},
			}),
		},
		Opts:          opts,
		ClientFactory: func(opts shared.RootOptions) (shared.Client, error) { return opts.NewClient() },
	}
	l.cmd.Flags().StringVar(&l.Path, "path", "", "Only list the comments on this page, e.g. /pricing")
	l.cmd.RunE = l.RunE
	shared.AddCmd(p, l.cmd)
}

func (l *ListPreviewCommentsCmd) RunE(_ *cobra.Command, args []string) error {
	client, err := l.ClientFactory(l.Opts)
	if err != nil {
		return fmt.Errorf("failed to create Codesphere client: %w", err)
	}

	wsId, err := l.Opts.GetWorkspaceId()
	if err != nil {
		return err
	}

	_, err = l.ListPreviewComments(client, wsId)
	return err
}

func (l *ListPreviewCommentsCmd) ListPreviewComments(client shared.Client, wsId int) ([]api.PreviewCommentThread, error) {
	threads, err := client.ListPreviewComments(wsId, l.Path)
	if err != nil {
		return nil, fmt.Errorf("failed to list preview comments: %w", err)
	}
	if threads == nil {
		threads = []api.PreviewCommentThread{}
	}

	switch l.Opts.OutputFormat {
	case shared.OutputFormatJSON:
		return threads, io.PrintJSON(threads)
	case shared.OutputFormatYAML:
		return threads, io.PrintYAML(threads)
	}

	t := io.GetTableWriter()
	t.AppendHeader(table.Row{"ID", "Page", "User ID", "Created", "Replies", "Resolved", "Content"})
	for _, th := range threads {
		t.AppendRow(table.Row{
			th.Id,
			th.Anchor.Path,
			th.UserId,
			th.CreatedAt.Format("2006-01-02 15:04"),
			len(th.Replies),
			th.Resolution != nil,
			summarize(th.Content),
		})
	}
	t.Render()

	return threads, nil
}

const maxContentLength = 60

// summarize returns the first line of a comment, cut to maxContentLength runes.
func summarize(content string) string {
	firstLine, _, multiLine := strings.Cut(content, "\n")
	runes := []rune(firstLine)
	if len(runes) > maxContentLength {
		return string(runes[:maxContentLength-3]) + "..."
	}
	if multiLine {
		return firstLine + " ..."
	}
	return firstLine
}
