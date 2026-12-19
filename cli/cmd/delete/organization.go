// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package delete

import (
	"fmt"
	"log"
	"slices"
	"strings"

	"github.com/codesphere-cloud/cs-go/api"
	"github.com/codesphere-cloud/cs-go/cli/cmd/shared"
	"github.com/codesphere-cloud/cs-go/pkg/io"
	"github.com/spf13/cobra"
)

type DeleteOrganizationCmd struct {
	cmd           *cobra.Command
	Opts          DeleteOrganizationOpts
	Prompt        Prompt
	ClientFactory func(shared.RootOptions) (shared.Client, error)
}

type DeleteOrganizationOpts struct {
	shared.RootOptions
	Confirmed bool
}

func AddDeleteOrganizationCmd(parent *cobra.Command, opts shared.RootOptions) {
	c := DeleteOrganizationCmd{
		cmd: &cobra.Command{
			Use:     "organization",
			Aliases: []string{"org"},
			Short:   "Delete organization",
			Long: io.Long(`Delete an organization after confirmation (requires cluster admin).

				The organization must not contain resource groups anymore. Its members, IdP mappings and role mappings are deleted with it.
				Select the organization using --org or CS_ORG_ID.
				Confirmation can be given interactively or with the --yes flag.`),
			Example: io.FormatExampleCommands("delete organization", []io.Example{
				{Cmd: "--org <orgId>", Desc: "Delete an organization after interactive confirmation"},
				{Cmd: "--org <orgId> --yes", Desc: "Delete an organization without confirmation prompt"},
			}),
		},
		Opts:          DeleteOrganizationOpts{RootOptions: opts},
		Prompt:        &io.Prompt{},
		ClientFactory: func(opts shared.RootOptions) (shared.Client, error) { return opts.NewClient() },
	}
	c.cmd.Flags().BoolVar(&c.Opts.Confirmed, "yes", false, "Confirm deletion of organization")

	c.cmd.RunE = c.RunE
	shared.AddCmd(parent, c.cmd)
}

func (c *DeleteOrganizationCmd) RunE(_ *cobra.Command, _ []string) error {
	orgId, err := shared.RequireOrganizationID(c.Opts.RootOptions)
	if err != nil {
		return err
	}
	client, err := c.ClientFactory(c.Opts.RootOptions)
	if err != nil {
		return fmt.Errorf("failed to create Codesphere client: %w", err)
	}
	return c.DeleteOrganization(client, orgId)
}

func (c *DeleteOrganizationCmd) DeleteOrganization(client shared.Client, orgId string) error {
	if !c.Opts.Confirmed {
		orgs, err := client.ListAllOrganizations()
		if err != nil {
			return fmt.Errorf("failed to look up organization %s: %w", orgId, err)
		}
		i := slices.IndexFunc(orgs, func(o api.Organization) bool { return strings.EqualFold(o.Id, orgId) })
		if i < 0 {
			return fmt.Errorf("organization %s not found", orgId)
		}
		if err := confirmByName(c.Prompt, fmt.Sprintf("organization '%s', ID %s,", orgs[i].Name, orgId), orgs[i].Name); err != nil {
			return err
		}
	}

	if err := client.DeleteOrganization(orgId); err != nil {
		return fmt.Errorf("failed to delete organization: %w", err)
	}

	log.Printf("Organization %s deleted successfully\n", orgId)
	return nil
}
