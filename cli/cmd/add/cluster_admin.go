// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package add

import (
	"fmt"

	"github.com/codesphere-cloud/cs-go/cli/cmd/shared"
	"github.com/codesphere-cloud/cs-go/pkg/io"
	"github.com/spf13/cobra"
)

type AddClusterAdminCmd struct {
	cmd           *cobra.Command
	Opts          AddClusterAdminOpts
	ClientFactory func(shared.RootOptions) (shared.Client, error)
}

type AddClusterAdminOpts struct {
	shared.RootOptions
	Email string
}

func AddAddClusterAdminCmd(parent *cobra.Command, opts shared.RootOptions) {
	c := AddClusterAdminCmd{
		cmd: &cobra.Command{
			Use:   "cluster-admin",
			Short: "Add cluster admin",
			Long:  "Grant a user cluster admin permissions (requires cluster admin).",
			Example: io.FormatExampleCommands("add cluster-admin", []io.Example{
				{Cmd: "-e admin@example.com", Desc: "Make a user cluster admin"},
			}),
		},
		Opts:          AddClusterAdminOpts{RootOptions: opts},
		ClientFactory: func(opts shared.RootOptions) (shared.Client, error) { return opts.NewClient() },
	}
	c.cmd.Flags().StringVarP(&c.Opts.Email, "email", "e", "", "Email of the user to make cluster admin")
	_ = c.cmd.MarkFlagRequired("email")

	c.cmd.RunE = c.RunE
	shared.AddCmd(parent, c.cmd)
}

func (c *AddClusterAdminCmd) RunE(_ *cobra.Command, _ []string) error {
	client, err := c.ClientFactory(c.Opts.RootOptions)
	if err != nil {
		return fmt.Errorf("failed to create Codesphere client: %w", err)
	}
	return c.AddClusterAdmin(client, c.Opts.Email)
}

func (c *AddClusterAdminCmd) AddClusterAdmin(client shared.Client, email string) error {
	if err := shared.ValidateEmail(email); err != nil {
		return err
	}

	if err := client.AddClusterAdmin(email); err != nil {
		return fmt.Errorf("failed to add cluster admin: %w", err)
	}
	return nil
}
