// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package add

import (
	"fmt"

	"github.com/codesphere-cloud/cs-go/api"
	"github.com/codesphere-cloud/cs-go/cli/cmd/shared"
	"github.com/codesphere-cloud/cs-go/pkg/io"
	"github.com/spf13/cobra"
)

type AddRoleMappingCmd struct {
	cmd           *cobra.Command
	Opts          AddRoleMappingOpts
	ClientFactory func(shared.RootOptions) (shared.Client, error)
}

type AddRoleMappingOpts struct {
	shared.RootOptions
	Mapping api.RoleMappingArgs
}

func AddAddRoleMappingCmd(parent *cobra.Command, opts shared.RootOptions) {
	c := AddRoleMappingCmd{
		cmd: &cobra.Command{
			Use:   "role-mapping",
			Short: "Add OIDC role mapping",
			Long: io.Long(`Grant users with a matching OIDC claim a role on a resource of an organization.

				An existing mapping of the same claim on the same resource is replaced, e.g. --relation member downgrades an admin mapping.
				Select the organization using --org or CS_ORG_ID.`),
			Example: io.FormatExampleCommands("add role-mapping", []io.Example{
				{Cmd: "--org <orgId> --claim-key groups --claim-value developers --resource-type resource_group --resource-id 42 --relation member", Desc: "Make users in the developers group members of resource group 42"},
			}),
		},
		Opts:          AddRoleMappingOpts{RootOptions: opts},
		ClientFactory: func(opts shared.RootOptions) (shared.Client, error) { return opts.NewClient() },
	}
	shared.AddRoleMappingFlags(c.cmd, &c.Opts.Mapping)

	c.cmd.RunE = c.RunE
	shared.AddCmd(parent, c.cmd)
}

func (c *AddRoleMappingCmd) RunE(_ *cobra.Command, _ []string) error {
	orgId, err := shared.RequireOrganizationID(c.Opts.RootOptions)
	if err != nil {
		return err
	}
	client, err := c.ClientFactory(c.Opts.RootOptions)
	if err != nil {
		return fmt.Errorf("failed to create Codesphere client: %w", err)
	}
	return c.AddRoleMapping(client, orgId, c.Opts.Mapping)
}

func (c *AddRoleMappingCmd) AddRoleMapping(client shared.Client, orgId string, mapping api.RoleMappingArgs) error {
	if err := shared.ValidateRoleMapping(mapping); err != nil {
		return err
	}

	if err := client.AddRoleMapping(orgId, mapping); err != nil {
		return fmt.Errorf("failed to add role mapping: %w", err)
	}
	return nil
}
