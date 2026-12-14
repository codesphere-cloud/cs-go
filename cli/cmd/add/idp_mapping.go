// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package add

import (
	"fmt"

	"github.com/codesphere-cloud/cs-go/cli/cmd/shared"
	"github.com/codesphere-cloud/cs-go/pkg/io"
	"github.com/spf13/cobra"
)

type AddIdpMappingCmd struct {
	cmd           *cobra.Command
	Opts          AddIdpMappingOpts
	ClientFactory func(shared.RootOptions) (shared.Client, error)
}

type AddIdpMappingOpts struct {
	shared.RootOptions
	ClaimKey   string
	ClaimValue string
}

func AddAddIdpMappingCmd(parent *cobra.Command, opts shared.RootOptions) {
	c := AddIdpMappingCmd{
		cmd: &cobra.Command{
			Use:   "idp-mapping",
			Short: "Add IdP organization mapping",
			Long: io.Long(`Map an identity provider claim to an organization (requires cluster admin).

				Users with a matching claim are assigned to the organization. Select the organization using --org or CS_ORG_ID.`),
			Example: io.FormatExampleCommands("add idp-mapping", []io.Example{
				{Cmd: "--org <orgId> --claim-key groups --claim-value developers", Desc: "Assign users in the developers group to an organization"},
			}),
		},
		Opts:          AddIdpMappingOpts{RootOptions: opts},
		ClientFactory: func(opts shared.RootOptions) (shared.Client, error) { return opts.NewClient() },
	}
	shared.AddClaimFlags(c.cmd, &c.Opts.ClaimKey, &c.Opts.ClaimValue)

	c.cmd.RunE = c.RunE
	shared.AddCmd(parent, c.cmd)
}

func (c *AddIdpMappingCmd) RunE(_ *cobra.Command, _ []string) error {
	orgId, err := shared.RequireOrganizationID(c.Opts.RootOptions)
	if err != nil {
		return err
	}
	client, err := c.ClientFactory(c.Opts.RootOptions)
	if err != nil {
		return fmt.Errorf("failed to create Codesphere client: %w", err)
	}
	return c.AddIdpMapping(client, c.Opts.ClaimKey, c.Opts.ClaimValue, orgId)
}

func (c *AddIdpMappingCmd) AddIdpMapping(client shared.Client, claimKey, claimValue, orgId string) error {
	if err := shared.ValidateClaim(claimKey, claimValue); err != nil {
		return err
	}

	if err := client.AddIdpMapping(claimKey, claimValue, orgId); err != nil {
		return fmt.Errorf("failed to add IdP mapping: %w", err)
	}
	return nil
}
