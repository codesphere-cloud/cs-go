// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package list

import (
	"fmt"

	"github.com/codesphere-cloud/cs-go/api"
	shared "github.com/codesphere-cloud/cs-go/cli/cmd/shared"
	"github.com/codesphere-cloud/cs-go/pkg/io"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
)

type ListRoleMappingsCmd struct {
	cmd           *cobra.Command
	Opts          *ListOptions
	ClientFactory func(shared.RootOptions) (shared.Client, error)
}

func AddListRoleMappingsCmd(p *cobra.Command, opts *ListOptions) {
	l := ListRoleMappingsCmd{
		cmd: &cobra.Command{
			Use:     "role-mappings",
			Aliases: []string{"role-mapping"},
			Short:   "List OIDC role mappings",
			Long:    `List the OIDC role mappings of an organization. Select the organization using --org or CS_ORG_ID.`,
			Example: io.FormatExampleCommands("list role-mappings", []io.Example{
				{Cmd: "--org <orgId>", Desc: "List all OIDC role mappings of an organization"},
			}),
		},
		Opts:          opts,
		ClientFactory: func(opts shared.RootOptions) (shared.Client, error) { return opts.NewClient() },
	}
	l.cmd.RunE = l.RunE
	shared.AddCmd(p, l.cmd)
}

func (l *ListRoleMappingsCmd) RunE(_ *cobra.Command, _ []string) error {
	orgId, err := shared.RequireOrganizationID(l.Opts.RootOptions)
	if err != nil {
		return err
	}
	client, err := l.ClientFactory(l.Opts)
	if err != nil {
		return fmt.Errorf("failed to create Codesphere client: %w", err)
	}
	_, err = l.ListRoleMappings(client, orgId)
	return err
}

func (l *ListRoleMappingsCmd) ListRoleMappings(client shared.Client, orgId string) ([]api.RoleMapping, error) {
	mappings, err := client.ListRoleMappings(orgId)
	if err != nil {
		return nil, fmt.Errorf("failed to list role mappings: %w", err)
	}

	switch l.Opts.OutputFormat {
	case shared.OutputFormatJSON:
		return mappings, io.PrintJSON(mappings)
	case shared.OutputFormatYAML:
		return mappings, io.PrintYAML(mappings)
	}

	t := io.GetTableWriter()
	t.AppendHeader(table.Row{"Claim Key", "Claim Value", "Resource Type", "Resource ID", "Relation"})
	for _, m := range mappings {
		t.AppendRow(table.Row{m.ClaimKey, m.ClaimValue, m.ResourceType, m.ResourceId, m.Relation})
	}
	t.Render()

	return mappings, nil
}
