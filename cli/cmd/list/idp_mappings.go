// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package list

import (
	"fmt"
	"time"

	"github.com/codesphere-cloud/cs-go/api"
	shared "github.com/codesphere-cloud/cs-go/cli/cmd/shared"
	"github.com/codesphere-cloud/cs-go/pkg/io"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
)

type ListIdpMappingsCmd struct {
	cmd           *cobra.Command
	Opts          *ListOptions
	ClientFactory func(shared.RootOptions) (shared.Client, error)
}

func AddListIdpMappingsCmd(p *cobra.Command, opts *ListOptions) {
	l := ListIdpMappingsCmd{
		cmd: &cobra.Command{
			Use:     "idp-mappings",
			Aliases: []string{"idp-mapping"},
			Short:   "List IdP organization mappings",
			Long:    `List the mappings from identity provider claims to organizations on the cluster (requires cluster admin)`,
			Example: io.FormatExampleCommands("list idp-mappings", []io.Example{
				{Desc: "List all IdP organization mappings"},
			}),
		},
		Opts:          opts,
		ClientFactory: func(opts shared.RootOptions) (shared.Client, error) { return opts.NewClient() },
	}
	l.cmd.RunE = l.RunE
	shared.AddCmd(p, l.cmd)
}

func (l *ListIdpMappingsCmd) RunE(_ *cobra.Command, _ []string) error {
	client, err := l.ClientFactory(l.Opts)
	if err != nil {
		return fmt.Errorf("failed to create Codesphere client: %w", err)
	}
	_, err = l.ListIdpMappings(client)
	return err
}

func (l *ListIdpMappingsCmd) ListIdpMappings(client shared.Client) ([]api.IdpMapping, error) {
	mappings, err := client.ListIdpMappings()
	if err != nil {
		return nil, fmt.Errorf("failed to list IdP mappings: %w", err)
	}

	switch l.Opts.OutputFormat {
	case shared.OutputFormatJSON:
		return mappings, io.PrintJSON(mappings)
	case shared.OutputFormatYAML:
		return mappings, io.PrintYAML(mappings)
	}

	t := io.GetTableWriter()
	t.AppendHeader(table.Row{"Claim Key", "Claim Value", "Organization ID", "Created At"})
	for _, m := range mappings {
		t.AppendRow(table.Row{m.ClaimKey, m.ClaimValue, m.OrganizationId, m.CreatedAt.Format(time.RFC3339)})
	}
	t.Render()

	return mappings, nil
}
