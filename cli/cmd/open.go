// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"log"

	"github.com/spf13/cobra"

	shared "github.com/codesphere-cloud/cs-go/v2/cli/cmd/shared"
	"github.com/codesphere-cloud/cs-go/v2/pkg/cs"
)

type OpenCmd struct {
	cmd *cobra.Command
}

func (c *OpenCmd) RunE(_ *cobra.Command, args []string) error {
	log.Println("Opening Codesphere IDE")
	return cs.NewBrowser().OpenIde("")
}

func AddOpenCmd(rootCmd *cobra.Command, opts *GlobalOptions) {
	open := OpenCmd{
		cmd: &cobra.Command{
			Use:   "open",
			Short: "Open the Codesphere IDE",
			Long:  `Open the Codesphere IDE.`,
		},
	}
	shared.AddCmd(rootCmd, open.cmd)
	open.cmd.RunE = open.RunE
	AddOpenWorkspaceCmd(open.cmd, opts)
}
