// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package api

import (
	"fmt"

	"github.com/codesphere-cloud/cs-go/v2/api/errors"
	"github.com/codesphere-cloud/cs-go/v2/api/openapi_client"

	"time"
)

func (c *Client) ListWorkspaces(teamId int) ([]Workspace, error) {
	workspaces, r, err := c.api.WorkspacesAPI.WorkspacesListWorkspaces(c.ctx, teamId).Execute()
	return workspaces, errors.FormatAPIError(r, err)
}

// ListPreviewComments lists the comment threads on the deployed frontend of a workspace.
// If path is not empty, only the threads on that page are listed.
func (c *Client) ListPreviewComments(workspaceId int, path string) ([]PreviewCommentThread, error) {
	req := c.api.WorkspacesAPI.WorkspacesListFrontendComments(c.ctx, workspaceId)
	if path != "" {
		req = req.Path(path)
	}
	threads, r, err := req.Execute()
	return threads, errors.FormatAPIError(r, err)
}

func (c *Client) GetWorkspace(workspaceId int) (Workspace, error) {
	workspace, r, err := c.api.WorkspacesAPI.WorkspacesGetWorkspace(c.ctx, workspaceId).Execute()

	if workspace != nil {
		return *workspace, errors.FormatAPIError(r, err)
	}
	return Workspace{}, errors.FormatAPIError(r, err)
}

func (c *Client) DeleteWorkspace(workspaceId int) error {
	r, err := c.api.WorkspacesAPI.WorkspacesDeleteWorkspace(c.ctx, workspaceId).Execute()
	return errors.FormatAPIError(r, err)
}

func (c *Client) WorkspaceStatus(workspaceId int) (*WorkspaceStatus, error) {
	status, r, err := c.api.WorkspacesAPI.WorkspacesGetWorkspaceStatus(c.ctx, workspaceId).Execute()
	return status, errors.FormatAPIError(r, err)
}

func (c *Client) CreateWorkspace(args CreateWorkspaceArgs) (*Workspace, error) {
	workspace, r, err := c.api.WorkspacesAPI.WorkspacesCreateWorkspace(c.ctx).WorkspacesCreateWorkspaceRequest(args).Execute()
	return workspace, errors.FormatAPIError(r, err)
}

func (c *Client) SetEnvVarOnWorkspace(workspaceId int, envVars map[string]string) error {
	vars := []openapi_client.WorkspacesCreateWorkspaceRequestEnvInner{}
	for k, v := range envVars {
		vars = append(vars, openapi_client.WorkspacesCreateWorkspaceRequestEnvInner{
			Name:  k,
			Value: v,
		})
	}

	req := c.api.WorkspacesAPI.WorkspacesSetEnvVar(c.ctx, workspaceId).
		WorkspacesCreateWorkspaceRequestEnvInner(vars)
	r, err := c.api.WorkspacesAPI.WorkspacesSetEnvVarExecute(req)
	return errors.FormatAPIError(r, err)
}

func (c *Client) ExecCommand(workspaceId int, command string, workdir string, env map[string]string) (string, string, error) {

	workdirP := &workdir
	if workdir == "" {
		workdirP = nil
	}
	cmd := openapi_client.WorkspacesExecuteCommandRequest{
		Command:    command,
		WorkingDir: workdirP,
		Env:        &env,
	}

	req := c.api.WorkspacesAPI.WorkspacesExecuteCommand(c.ctx, workspaceId).WorkspacesExecuteCommandRequest(cmd)
	res, r, err := req.Execute()

	if err != nil {
		return "", "", errors.FormatAPIError(r, err)
	}
	if res == nil {
		return "", "", errors.FormatAPIError(r, err)
	}
	return res.Output, res.Error, errors.FormatAPIError(r, err)
}

func (c *Client) DeployLandscape(wsId int, profile string) error {
	if profile == "ci.yml" || profile == "" {
		req := c.api.WorkspacesAPI.WorkspacesDeployLandscape(c.ctx, wsId)
		r, err := req.Execute()
		return errors.FormatAPIError(r, err)
	}
	req := c.api.WorkspacesAPI.WorkspacesDeployLandscape1(c.ctx, wsId, profile)
	r, err := req.Execute()
	return errors.FormatAPIError(r, err)
}

func (c *Client) StartPipelineStage(wsId int, profile string, stage string) error {
	if profile == "ci.yml" || profile == "" {
		req := c.api.WorkspacesAPI.WorkspacesStartPipelineStage(c.ctx, wsId, stage)
		r, err := req.Execute()
		return errors.FormatAPIError(r, err)
	}
	req := c.api.WorkspacesAPI.WorkspacesStartPipelineStage1(c.ctx, wsId, stage, profile)
	r, err := req.Execute()
	return errors.FormatAPIError(r, err)
}

// StopPipelineStage stops the currently running pipeline, so selection of a pipeline is not supported.
func (c *Client) StopPipelineStage(wsId int, stage string) error {
	req := c.api.WorkspacesAPI.WorkspacesStopPipelineStage(c.ctx, wsId, stage)
	r, err := req.Execute()
	return errors.FormatAPIError(r, err)
}

func (c *Client) GetPipelineState(wsId int, stage string) ([]PipelineStatus, error) {
	req := c.api.WorkspacesAPI.WorkspacesPipelineStatus(c.ctx, wsId, stage)
	res, r, err := req.Execute()
	return res, errors.FormatAPIError(r, err)
}

// ScaleWorkspace sets the number of replicas for a workspace.
// For on-demand workspaces, setting replicas to 1 wakes up the workspace.
func (c *Client) ScaleWorkspace(wsId int, replicas int) error {
	req := c.api.WorkspacesAPI.WorkspacesUpdateWorkspace(c.ctx, wsId).
		WorkspacesUpdateWorkspaceRequest(openapi_client.WorkspacesUpdateWorkspaceRequest{
			Replicas: &replicas,
		})
	r, err := req.Execute()
	return errors.FormatAPIError(r, err)
}

// StartWorkspace triggers the start of a workspace through the start endpoint.
// It does not wait for the workspace to be running; use WaitForWorkspaceRunning.
// Starting a workspace that is already running or still deploying succeeds.
func (c *Client) StartWorkspace(wsId int) error {
	req := c.api.WorkspacesAPI.WorkspacesStartWorkspace(c.ctx, wsId)
	r, err := req.Execute()
	return errors.FormatAPIError(r, err)
}

// ScaleLandscapeServices scales landscape services by name.
// The services map contains service name -> replica count.
func (c *Client) ScaleLandscapeServices(wsId int, services map[string]int) error {
	req := c.api.WorkspacesAPI.WorkspacesScaleLandscapeServices(c.ctx, wsId).
		RequestBody(services)
	resp, err := req.Execute()
	return errors.FormatAPIError(resp, err)
}

// Waits for a given workspace to be running.
//
// Returns [TimedOut] error if the workspace does not become running in time.
func (client *Client) WaitForWorkspaceRunning(workspace *Workspace, timeout time.Duration) error {
	delay := 5 * time.Second

	maxWaitTime := client.time.Now().Add(timeout)
	for {
		status, err := client.WorkspaceStatus(workspace.Id)
		if err == nil && status.IsRunning {
			return nil
		}

		// Never sleep past the deadline, so a short timeout is not
		// stretched to the full polling delay.
		remaining := maxWaitTime.Sub(client.time.Now())
		if remaining <= 0 {
			if err != nil {
				return err
			}
			break
		}
		client.time.Sleep(min(delay, remaining))
	}

	return errors.TimedOut(
		fmt.Sprintf("waiting for workspace %s(%d) to be ready", workspace.Name, workspace.Id),
		timeout)
}

type DeployWorkspaceArgs struct {
	TeamId        int
	PlanId        int
	Name          string
	EnvVars       map[string]string
	VpnConfigName *string //must be nil to use default

	IsPrivateRepo bool
	GitUrl        *string //must be nil to use default
	Branch        *string //must be nil to use default
	BaseImage     *string //must be nil to use default
	Restricted    *bool   //must be nil to use default

	Timeout time.Duration
}

// Deploys a workspace with the given configuration.
//
// Returns [TimedOut] error if the timeout is reached
func (client Client) DeployWorkspace(args DeployWorkspaceArgs) (*Workspace, error) {
	createArgs := CreateWorkspaceArgs{
		ResourceGroupId:   args.TeamId,
		Name:              args.Name,
		PlanId:            args.PlanId,
		IsPrivateRepo:     args.IsPrivateRepo,
		GitUrl:            args.GitUrl,
		InitialBranch:     args.Branch,
		BaseImage:         args.BaseImage,
		Restricted:        args.Restricted,
		SourceWorkspaceId: nil,
		WelcomeMessage:    nil,
		Replicas:          1,
		VpnConfig:         args.VpnConfigName,
	}

	var workspace *Workspace
	var err error
	for attempt := 0; attempt < 5; attempt++ {
		workspace, err = client.CreateWorkspace(createArgs)
		if err == nil {
			break
		}
		if !errors.IsRetryable(err) {
			return nil, err
		}
		client.time.Sleep(time.Duration(attempt+1) * 5 * time.Second)
	}
	if err != nil {
		return nil, err
	}
	if err := client.WaitForWorkspaceRunning(workspace, args.Timeout); err != nil {
		return workspace, err
	}

	if len(args.EnvVars) != 0 {
		if err := client.SetEnvVarOnWorkspace(workspace.Id, args.EnvVars); err != nil {
			return workspace, err
		}
	}
	return workspace, nil
}

// GitPullOptions are the optional settings of a git pull in a workspace.
type GitPullOptions struct {
	// Also initializes and updates all submodules after the pull.
	RecurseSubmodules bool
	// Keeps Git LFS from downloading objects, so that their pointer files stay
	// in the working tree.
	SkipLfs bool
}

func (c Client) GitPull(workspaceId int, remote string, branch string, opts GitPullOptions) error {
	// The body is always set. Without it the generated client sends the JSON
	// value null as the body.
	body := openapi_client.WorkspacesGitPull2Request{
		RecurseSubmodules: &opts.RecurseSubmodules,
		SkipLfs:           &opts.SkipLfs,
	}
	if remote == "" {
		req := c.api.WorkspacesAPI.WorkspacesGitPull(c.ctx, workspaceId).WorkspacesGitPull2Request(body)
		r, err := req.Execute()
		return errors.FormatAPIError(r, err)
	}

	req := c.api.WorkspacesAPI.WorkspacesGitPull2(c.ctx, workspaceId, remote, branch).WorkspacesGitPull2Request(body)
	r, err := req.Execute()
	return errors.FormatAPIError(r, err)
}

func (c *Client) GetLogsOfStage(workspaceId int, stage string, step int) (*openapi_client.WorkspacesLogs200Response, error) {
	resp, r, err := c.api.WorkspacesAPI.WorkspacesLogs(c.ctx, workspaceId, stage, step).Execute()
	return resp, errors.FormatAPIError(r, err)
}

func (c *Client) GetLogsOfReplica(workspaceId int, step int, replica string) (*openapi_client.WorkspacesReplicaLogs200Response, error) {
	resp, r, err := c.api.WorkspacesAPI.WorkspacesReplicaLogs(c.ctx, workspaceId, step, replica).Execute()
	return resp, errors.FormatAPIError(r, err)
}

func (c *Client) GetLogsOfServer(workspaceId int, step int, server string) (*openapi_client.WorkspacesServerLogs200Response, error) {
	resp, r, err := c.api.WorkspacesAPI.WorkspacesServerLogs(c.ctx, workspaceId, step, server).Execute()
	return resp, errors.FormatAPIError(r, err)
}
