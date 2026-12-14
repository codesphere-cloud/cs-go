// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package delete

import (
	"fmt"

	"github.com/codesphere-cloud/cs-go/api"
	"github.com/codesphere-cloud/cs-go/cli/cmd/shared"
	"github.com/codesphere-cloud/cs-go/pkg/io"
	"github.com/spf13/cobra"
)

type DeleteRoleMappingCmd struct {
	cmd           *cobra.Command
	Opts          DeleteRoleMappingOpts
	ClientFactory func(shared.RootOptions) (shared.Client, error)
}

type DeleteRoleMappingOpts struct {
	shared.RootOptions
	Mapping api.RoleMappingArgs
}

func AddDeleteRoleMappingCmd(parent *cobra.Command, opts shared.RootOptions) {
	c := DeleteRoleMappingCmd{
		cmd: &cobra.Command{
			Use:   "role-mapping",
			Short: "Delete OIDC role mapping",
			Long:  "Delete an OIDC role mapping of an organization. Select the organization using --org or CS_ORG_ID.",
			Example: io.FormatExampleCommands("delete role-mapping", []io.Example{
				{Cmd: "--org <orgId> --claim-key groups --claim-value developers --resource-type resource_group --resource-id 42 --relation member", Desc: "Delete a role mapping"},
			}),
		},
		Opts:          DeleteRoleMappingOpts{RootOptions: opts},
		ClientFactory: func(opts shared.RootOptions) (shared.Client, error) { return opts.NewClient() },
	}
	shared.AddRoleMappingFlags(c.cmd, &c.Opts.Mapping)

	c.cmd.RunE = c.RunE
	shared.AddCmd(parent, c.cmd)
}

func (c *DeleteRoleMappingCmd) RunE(_ *cobra.Command, _ []string) error {
	orgId, err := shared.RequireOrganizationID(c.Opts.RootOptions)
	if err != nil {
		return err
	}
	client, err := c.ClientFactory(c.Opts.RootOptions)
	if err != nil {
		return fmt.Errorf("failed to create Codesphere client: %w", err)
	}
	return c.DeleteRoleMapping(client, orgId, c.Opts.Mapping)
}

func (c *DeleteRoleMappingCmd) DeleteRoleMapping(client shared.Client, orgId string, mapping api.RoleMappingArgs) error {
	if err := shared.ValidateRoleMapping(mapping); err != nil {
		return err
	}

	if err := client.DeleteRoleMapping(orgId, mapping); err != nil {
		return fmt.Errorf("failed to delete role mapping: %w", err)
	}
	return nil
}
