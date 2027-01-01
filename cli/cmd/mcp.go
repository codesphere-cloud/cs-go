// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	shared "github.com/codesphere-cloud/cs-go/v2/cli/cmd/shared"
	mcpserver "github.com/codesphere-cloud/cs-go/v2/mcp-server"
	csio "github.com/codesphere-cloud/cs-go/v2/pkg/io"
	"github.com/spf13/cobra"
)

type McpCmd struct {
	cmd *cobra.Command
}

func (c *McpCmd) RunE(_ *cobra.Command, args []string) error {
	return mcpserver.Run()
}

func AddMcpCmd(rootCmd *cobra.Command) {
	mcp := McpCmd{
		cmd: &cobra.Command{
			Use:   "mcp",
			Short: "Runs the MCP server for Codesphere",
			Long: csio.Long(`Runs the Model Context Protocol (MCP) server for Codesphere.
			
				The Codesphere MCP (Model Context Protocol) Server allows you to interact with your Codesphere workspaces and teams directly from within MCP-compatible AI assistants.
				Add the Codesphere MCP Server to your MCP client configuration settings.
				Example configuration:
				{
					"mcpServers": {
						"codesphere": {
							"command": "cs",
							"args": [
								"mcp"
							],
							"env": {
								"CS_TOKEN": "your-api-token-here"
							}
						}
					}
				}
				Set CS_API to use a Codesphere instance other than the default https://cloud.codesphere.com/api.
				Documentation: https://docs.codesphere.com/apis-and-automations/mcp-server
			`),
		},
	}
	mcp.cmd.RunE = mcp.RunE
	shared.AddCmd(rootCmd, mcp.cmd)
}
