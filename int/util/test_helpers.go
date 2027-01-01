// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package util

import (
	"os"
	"strconv"

	"github.com/codesphere-cloud/cs-go/v2/pkg/cs"
	ginkgo "github.com/onsi/ginkgo/v2"
)

func FailIfMissingEnvVars() (teamId, token string) {
	id, err := cs.NewEnv().GetTeamId()
	if err != nil {
		ginkgo.Fail(err.Error())
	}
	if id < 0 {
		ginkgo.Fail("Set CS_RESOURCE_GROUP_ID or CS_TEAM_ID to a non-negative resource group ID")
	}
	teamId = strconv.Itoa(id)

	token = os.Getenv("CS_TOKEN")
	if token == "" {
		ginkgo.Fail("CS_TOKEN environment variable not set")
	}

	return teamId, token
}

// WithClearedWorkspaceEnv temporarily unsets CS_WORKSPACE_ID and WORKSPACE_ID,
// calls fn, then restores the original values.
func WithClearedWorkspaceEnv(fn func()) {
	originalWsId := os.Getenv("CS_WORKSPACE_ID")
	originalWsIdFallback := os.Getenv("WORKSPACE_ID")
	_ = os.Unsetenv("CS_WORKSPACE_ID")
	_ = os.Unsetenv("WORKSPACE_ID")
	defer func() {
		_ = os.Setenv("CS_WORKSPACE_ID", originalWsId)
		_ = os.Setenv("WORKSPACE_ID", originalWsIdFallback)
	}()
	fn()
}
