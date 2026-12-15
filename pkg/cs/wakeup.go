// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package cs

import (
	"fmt"
	"log"
	"time"

	"github.com/codesphere-cloud/cs-go/api"
)

// Client is the API contract needed to wake up a workspace.
type Client interface {
	GetWorkspace(workspaceId int) (api.Workspace, error)
	WorkspaceStatus(workspaceId int) (*api.WorkspaceStatus, error)
	StartWorkspace(wsId int) error
	WaitForWorkspaceRunning(workspace *api.Workspace, timeout time.Duration) error
}

// WakeUpResult describes a workspace after WakeUpWorkspace made sure it runs.
type WakeUpResult struct {
	Workspace *api.Workspace
	// AlreadyRunning is true when the workspace was running before the call,
	// so no start was triggered.
	AlreadyRunning bool
}

// WakeUpWorkspace returns the workspace after making sure it is running. If it
// is stopped, it starts the workspace through the start endpoint and waits up
// to timeout for it to run. It does not scale the workspace.
//
// Use WakeUpWorkspaceWithResult to also learn whether it was already running.
func WakeUpWorkspace(client Client, wsId int, timeout time.Duration) (*api.Workspace, error) {
	result, err := WakeUpWorkspaceWithResult(client, wsId, timeout)
	if err != nil {
		return nil, err
	}
	return result.Workspace, nil
}

// WakeUpWorkspaceWithResult works like WakeUpWorkspace and also reports
// whether the workspace was already running before the call.
func WakeUpWorkspaceWithResult(client Client, wsId int, timeout time.Duration) (*WakeUpResult, error) {
	workspace, err := client.GetWorkspace(wsId)
	if err != nil {
		return nil, fmt.Errorf("failed to get workspace: %w", err)
	}

	status, err := client.WorkspaceStatus(wsId)
	if err != nil {
		return nil, fmt.Errorf("failed to get workspace status: %w", err)
	}
	if status.IsRunning {
		log.Printf("Workspace %d (%s) is already running\n", wsId, workspace.Name)
		return &WakeUpResult{Workspace: &workspace, AlreadyRunning: true}, nil
	}

	log.Printf("Waking up workspace %d (%s)...\n", wsId, workspace.Name)
	err = client.StartWorkspace(wsId)
	if err != nil {
		return nil, fmt.Errorf("failed to start workspace: %w", err)
	}

	log.Printf("Waiting for workspace %d to be running...\n", wsId)
	err = client.WaitForWorkspaceRunning(&workspace, timeout)
	if err != nil {
		return nil, fmt.Errorf("workspace did not become running: %w", err)
	}
	return &WakeUpResult{Workspace: &workspace}, nil
}
