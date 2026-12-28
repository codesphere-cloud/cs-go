// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/codesphere-cloud/cs-go/v2/api"
	apierrors "github.com/codesphere-cloud/cs-go/v2/api/errors"
	"github.com/codesphere-cloud/cs-go/v2/pkg/cs"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type ListWorkspacesArgs struct {
	TeamId int `json:"teamId" jsonschema:"ID of the resource group to list workspaces for"`
}

type GetWorkspaceArgs struct {
	WorkspaceId int `json:"workspaceId" jsonschema:"ID of the workspace to get"`
}

type ListPreviewCommentsArgs struct {
	WorkspaceId int    `json:"workspaceId" jsonschema:"ID of the workspace"`
	Path        string `json:"path,omitempty" jsonschema:"Optional page path, e.g. /pricing, to only list the comments on that page"`
}

type DeleteWorkspaceArgs struct {
	WorkspaceId int `json:"workspaceId" jsonschema:"ID of the workspace to delete"`
}

type WorkspaceStatusArgs struct {
	WorkspaceId int `json:"workspaceId" jsonschema:"ID of the workspace"`
}

type CreateWorkspaceInput struct {
	TeamId        int     `json:"teamId" jsonschema:"ID of the resource group to create the workspace in"`
	Name          string  `json:"name" jsonschema:"Name of the workspace"`
	PlanId        int     `json:"planId" jsonschema:"Plan ID for the workspace (e.g. 1 for basic)"`
	IsPrivateRepo bool    `json:"isPrivateRepo" jsonschema:"Whether the repository is private"`
	Replicas      int     `json:"replicas" jsonschema:"Number of replicas, usually 1"`
	BaseImage     *string `json:"baseImage,omitempty" jsonschema:"Optional base image name"`
	GitUrl        *string `json:"gitUrl,omitempty" jsonschema:"Optional git repository URL"`
	InitialBranch *string `json:"initialBranch,omitempty" jsonschema:"Optional initial branch"`
}

type SetEnvVarArgs struct {
	WorkspaceId int               `json:"workspaceId" jsonschema:"ID of the workspace"`
	EnvVars     map[string]string `json:"envVars" jsonschema:"Key-value map of environment variables"`
}

type ExecCommandArgs struct {
	WorkspaceId int               `json:"workspaceId" jsonschema:"ID of the workspace"`
	Command     string            `json:"command" jsonschema:"Command to execute"`
	Workdir     string            `json:"workdir" jsonschema:"Working directory"`
	Env         map[string]string `json:"env" jsonschema:"Environment variables to pass"`
}

type DeployLandscapeArgs struct {
	WorkspaceId int    `json:"workspaceId" jsonschema:"ID of the workspace"`
	Profile     string `json:"profile" jsonschema:"The landscape profile"`
}

type StartPipelineStageArgs struct {
	WorkspaceId int    `json:"workspaceId" jsonschema:"ID of the workspace"`
	Profile     string `json:"profile" jsonschema:"Profile name"`
	Stage       string `json:"stage" jsonschema:"Stage name"`
}

// StopPipelineStageArgs has no Profile field, unlike StartPipelineStageArgs:
// The API stops the currently running pipeline as only one can run at a time.
type StopPipelineStageArgs struct {
	WorkspaceId int    `json:"workspaceId" jsonschema:"ID of the workspace"`
	Stage       string `json:"stage" jsonschema:"Stage name"`
}

type GetPipelineStateArgs struct {
	WorkspaceId int    `json:"workspaceId" jsonschema:"ID of the workspace"`
	Stage       string `json:"stage" jsonschema:"Stage name"`
}

type ScaleWorkspaceArgs struct {
	WorkspaceId int `json:"workspaceId" jsonschema:"ID of the workspace"`
	Replicas    int `json:"replicas" jsonschema:"Number of replicas"`
}

type WakeUpWorkspaceArgs struct {
	WorkspaceId    int  `json:"workspaceId" jsonschema:"ID of the workspace to wake up"`
	TimeoutSeconds *int `json:"timeoutSeconds,omitempty" jsonschema:"Seconds to wait for the workspace to run, 1 to 3600 (default 120)"`
}

type WakeUpWorkspaceResult struct {
	IsRunning      bool `json:"isRunning"`
	AlreadyRunning bool `json:"alreadyRunning"`
}

// DefaultWakeUpTimeout is how long wake_up_workspace waits when the caller
// sets no timeout.
const DefaultWakeUpTimeout = 120 * time.Second

// MaxWakeUpTimeoutSeconds is the longest wait wake_up_workspace accepts. It
// also keeps the conversion to time.Duration far from overflowing.
const MaxWakeUpTimeoutSeconds = 3600

const wakeUpWorkspaceDescription = "Wake up an on-demand workspace that is asleep and wait until it is running. " +
	"Call this when workspace_status reports isRunning: false, or when exec_command fails with " +
	"\"Workspace is not running\". It uses the start endpoint instead of scaling the workspace " +
	"and returns {isRunning, alreadyRunning}. Polling workspace_status does not wake a workspace."

// WakeUpWorkspace is the handler logic of the wake_up_workspace tool.
func WakeUpWorkspace(client cs.Client, args WakeUpWorkspaceArgs) (*WakeUpWorkspaceResult, error) {
	timeout := DefaultWakeUpTimeout
	if args.TimeoutSeconds != nil {
		if *args.TimeoutSeconds < 1 || *args.TimeoutSeconds > MaxWakeUpTimeoutSeconds {
			return nil, fmt.Errorf("timeoutSeconds must be between 1 and %d, got %d", MaxWakeUpTimeoutSeconds, *args.TimeoutSeconds)
		}
		timeout = time.Duration(*args.TimeoutSeconds) * time.Second
	}

	result, err := cs.WakeUpWorkspaceWithResult(client, args.WorkspaceId, timeout)
	if err != nil {
		var timedOut *apierrors.TimedOutError
		if errors.As(err, &timedOut) {
			return nil, fmt.Errorf("workspace %d was started but is not running after %s; "+
				"check workspace_status or call wake_up_workspace again with a longer timeoutSeconds: %w",
				args.WorkspaceId, timeout, err)
		}
		return nil, fmt.Errorf("failed to wake up workspace %d: %w", args.WorkspaceId, err)
	}
	return &WakeUpWorkspaceResult{IsRunning: true, AlreadyRunning: result.AlreadyRunning}, nil
}

// ExecCommandError adds a hint to wake_up_workspace when a command failed
// because the workspace is asleep.
func ExecCommandError(workspaceId int, err error) error {
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "workspace is not running") {
		return err
	}
	return fmt.Errorf("%w; the workspace is asleep: call wake_up_workspace with workspaceId %d, then retry", err, workspaceId)
}

type ScaleLandscapeServicesArgs struct {
	WorkspaceId int            `json:"workspaceId" jsonschema:"ID of the workspace"`
	Services    map[string]int `json:"services" jsonschema:"Map of service name to replica count"`
}

type GetLogsOfStageArgs struct {
	WorkspaceId int    `json:"workspaceId" jsonschema:"ID of the workspace"`
	Stage       string `json:"stage" jsonschema:"Stage name, like 'run'"`
	Step        int    `json:"step" jsonschema:"Index of execution step (default 0)"`
}

type GetLogsOfReplicaArgs struct {
	WorkspaceId int    `json:"workspaceId" jsonschema:"ID of the workspace"`
	Step        int    `json:"step" jsonschema:"Index of execution step (default 0)"`
	Replica     string `json:"replica" jsonschema:"ID of server replica"`
}

type GetLogsOfServerArgs struct {
	WorkspaceId int    `json:"workspaceId" jsonschema:"ID of the workspace"`
	Step        int    `json:"step" jsonschema:"Index of execution step (default 0)"`
	Server      string `json:"server" jsonschema:"Name of the landscape server"`
}

func RegisterWorkspaceTools(server *mcp.Server, client *api.Client) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_workspaces",
		Description: "List all workspaces for a given resource group",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args ListWorkspacesArgs) (*mcp.CallToolResult, any, error) {
		workspaces, err := client.ListWorkspaces(args.TeamId)
		if err != nil {
			return &mcp.CallToolResult{IsError: true}, nil, err
		}
		return nil, itemsResult(workspaces), nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_workspace",
		Description: "Get details for a specific workspace",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args GetWorkspaceArgs) (*mcp.CallToolResult, any, error) {
		workspace, err := client.GetWorkspace(args.WorkspaceId)
		if err != nil {
			return &mcp.CallToolResult{IsError: true}, nil, err
		}
		return nil, workspace, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_preview_comments",
		Description: "List the comment threads on the deployed frontend (preview) of a workspace, oldest first, with their replies and resolution. anchor.path is the page and anchor.selector the CSS selector of the commented element. resolution is only set while the thread is resolved. Needs the preview comments feature on the Codesphere instance; where it is off, the API answers with 404.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args ListPreviewCommentsArgs) (*mcp.CallToolResult, any, error) {
		threads, err := client.ListPreviewComments(args.WorkspaceId, args.Path)
		if err != nil {
			return &mcp.CallToolResult{IsError: true}, nil, err
		}
		return nil, itemsResult(threads), nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "delete_workspace",
		Description: "Delete a workspace by ID",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args DeleteWorkspaceArgs) (*mcp.CallToolResult, any, error) {
		err := client.DeleteWorkspace(args.WorkspaceId)
		if err != nil {
			return &mcp.CallToolResult{IsError: true}, nil, err
		}
		return nil, map[string]string{"status": "deleted"}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "workspace_status",
		Description: "Get the runtime status of a workspace",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args WorkspaceStatusArgs) (*mcp.CallToolResult, any, error) {
		status, err := client.WorkspaceStatus(args.WorkspaceId)
		if err != nil {
			return &mcp.CallToolResult{IsError: true}, nil, err
		}
		return nil, status, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "create_workspace",
		Description: "Create a new workspace",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args CreateWorkspaceInput) (*mcp.CallToolResult, any, error) {
		apiArgs := api.CreateWorkspaceArgs{
			ResourceGroupId: args.TeamId,
			Name:            args.Name,
			PlanId:          args.PlanId,
			IsPrivateRepo:   args.IsPrivateRepo,
			Replicas:        args.Replicas,
			BaseImage:       args.BaseImage,
			GitUrl:          args.GitUrl,
			InitialBranch:   args.InitialBranch,
		}
		workspace, err := client.CreateWorkspace(apiArgs)
		if err != nil {
			return &mcp.CallToolResult{IsError: true}, nil, err
		}
		return nil, workspace, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "set_workspace_env_var",
		Description: "Set environment variables on a workspace",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args SetEnvVarArgs) (*mcp.CallToolResult, any, error) {
		err := client.SetEnvVarOnWorkspace(args.WorkspaceId, args.EnvVars)
		if err != nil {
			return &mcp.CallToolResult{IsError: true}, nil, err
		}
		return nil, map[string]string{"status": "success"}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "exec_command",
		Description: "Execute a command inside a workspace",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args ExecCommandArgs) (*mcp.CallToolResult, any, error) {
		stdout, stderr, err := client.ExecCommand(args.WorkspaceId, args.Command, args.Workdir, args.Env)
		if err != nil {
			return &mcp.CallToolResult{IsError: true}, nil, ExecCommandError(args.WorkspaceId, err)
		}
		return nil, map[string]string{"stdout": stdout, "stderr": stderr}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "deploy_landscape",
		Description: "Deploy a workspace landscape",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args DeployLandscapeArgs) (*mcp.CallToolResult, any, error) {
		err := client.DeployLandscape(args.WorkspaceId, args.Profile)
		if err != nil {
			return &mcp.CallToolResult{IsError: true}, nil, err
		}
		return nil, map[string]string{"status": "started"}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "start_pipeline_stage",
		Description: "Start a CI pipeline stage",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args StartPipelineStageArgs) (*mcp.CallToolResult, any, error) {
		err := client.StartPipelineStage(args.WorkspaceId, args.Profile, args.Stage)
		if err != nil {
			return &mcp.CallToolResult{IsError: true}, nil, err
		}
		return nil, map[string]string{"status": "started"}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "stop_pipeline_stage",
		Description: "Stop a CI pipeline stage",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args StopPipelineStageArgs) (*mcp.CallToolResult, any, error) {
		err := client.StopPipelineStage(args.WorkspaceId, args.Stage)
		if err != nil {
			return &mcp.CallToolResult{IsError: true}, nil, err
		}
		return nil, map[string]string{"status": "stopped"}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_pipeline_state",
		Description: "Get the status of a pipeline stage",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args GetPipelineStateArgs) (*mcp.CallToolResult, any, error) {
		states, err := client.GetPipelineState(args.WorkspaceId, args.Stage)
		if err != nil {
			return &mcp.CallToolResult{IsError: true}, nil, err
		}
		return nil, itemsResult(states), nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "scale_workspace",
		Description: "Scale the number of replicas for a workspace",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args ScaleWorkspaceArgs) (*mcp.CallToolResult, any, error) {
		err := client.ScaleWorkspace(args.WorkspaceId, args.Replicas)
		if err != nil {
			return &mcp.CallToolResult{IsError: true}, nil, err
		}
		return nil, map[string]string{"status": "scaled"}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "wake_up_workspace",
		Description: wakeUpWorkspaceDescription,
	}, func(ctx context.Context, req *mcp.CallToolRequest, args WakeUpWorkspaceArgs) (*mcp.CallToolResult, any, error) {
		result, err := WakeUpWorkspace(client, args)
		if err != nil {
			return &mcp.CallToolResult{IsError: true}, nil, err
		}
		return nil, result, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "scale_landscape_services",
		Description: "Scale specific services in a landscape",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args ScaleLandscapeServicesArgs) (*mcp.CallToolResult, any, error) {
		err := client.ScaleLandscapeServices(args.WorkspaceId, args.Services)
		if err != nil {
			return &mcp.CallToolResult{IsError: true}, nil, err
		}
		return nil, map[string]string{"status": "scaled"}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_logs_of_stage",
		Description: "Retrieve logs of a workspace by stage",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args GetLogsOfStageArgs) (*mcp.CallToolResult, any, error) {
		logs, err := client.GetLogsOfStage(args.WorkspaceId, args.Stage, args.Step)
		if err != nil {
			return &mcp.CallToolResult{IsError: true}, nil, err
		}
		return nil, logs, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_logs_of_replica",
		Description: "Retrieve logs of a workspace by replica",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args GetLogsOfReplicaArgs) (*mcp.CallToolResult, any, error) {
		logs, err := client.GetLogsOfReplica(args.WorkspaceId, args.Step, args.Replica)
		if err != nil {
			return &mcp.CallToolResult{IsError: true}, nil, err
		}
		return nil, logs, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_logs_of_server",
		Description: "Retrieve logs of a workspace by server",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args GetLogsOfServerArgs) (*mcp.CallToolResult, any, error) {
		logs, err := client.GetLogsOfServer(args.WorkspaceId, args.Step, args.Server)
		if err != nil {
			return &mcp.CallToolResult{IsError: true}, nil, err
		}
		return nil, logs, nil
	})
}
