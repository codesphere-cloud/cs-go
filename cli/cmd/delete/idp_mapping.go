// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package delete

import (
	"fmt"

	"github.com/codesphere-cloud/cs-go/cli/cmd/shared"
	"github.com/codesphere-cloud/cs-go/pkg/io"
	"github.com/spf13/cobra"
)

type DeleteIdpMappingCmd struct {
	cmd           *cobra.Command
	Opts          DeleteIdpMappingOpts
	ClientFactory func(shared.RootOptions) (shared.Client, error)
}

type DeleteIdpMappingOpts struct {
	shared.RootOptions
	ClaimKey   string
	ClaimValue string
}

func AddDeleteIdpMappingCmd(parent *cobra.Command, opts shared.RootOptions) {
	c := DeleteIdpMappingCmd{
		cmd: &cobra.Command{
			Use:   "idp-mapping",
			Short: "Delete IdP organization mapping",
			Long:  "Delete the mapping of an identity provider claim to an organization (requires cluster admin).",
			Example: io.FormatExampleCommands("delete idp-mapping", []io.Example{
				{Cmd: "--claim-key groups --claim-value developers", Desc: "Delete the mapping for the developers group"},
			}),
		},
		Opts:          DeleteIdpMappingOpts{RootOptions: opts},
		ClientFactory: func(opts shared.RootOptions) (shared.Client, error) { return opts.NewClient() },
	}
	shared.AddClaimFlags(c.cmd, &c.Opts.ClaimKey, &c.Opts.ClaimValue)

	c.cmd.RunE = c.RunE
	shared.AddCmd(parent, c.cmd)
}

func (c *DeleteIdpMappingCmd) RunE(_ *cobra.Command, _ []string) error {
	client, err := c.ClientFactory(c.Opts.RootOptions)
	if err != nil {
		return fmt.Errorf("failed to create Codesphere client: %w", err)
	}
	return c.DeleteIdpMapping(client, c.Opts.ClaimKey, c.Opts.ClaimValue)
}

func (c *DeleteIdpMappingCmd) DeleteIdpMapping(client shared.Client, claimKey, claimValue string) error {
	if err := shared.ValidateClaim(claimKey, claimValue); err != nil {
		return err
	}

	if err := client.DeleteIdpMapping(claimKey, claimValue); err != nil {
		return fmt.Errorf("failed to delete IdP mapping: %w", err)
	}
	return nil
}
