// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	shared "github.com/codesphere-cloud/cs-go/v2/cli/cmd/shared"
	"github.com/codesphere-cloud/cs-go/v2/pkg/io"
	"github.com/spf13/cobra"
)

type GitCmd struct {
	cmd *cobra.Command
}

func AddGitCmd(rootCmd *cobra.Command, opts *GlobalOptions) {
	git := GitCmd{
		cmd: &cobra.Command{
			Use:   "git",
			Short: "Interacting with the git repository of the workspace",
			Long: io.Long(`Interact with the git repository of the workspace

				Run git commands inside the workspace,
				like pulling or switching to a specific branch.`),
		},
	}
	shared.AddCmd(rootCmd, git.cmd)

	// Add child commands here
	AddGitPullCmd(git.cmd, opts)
}
