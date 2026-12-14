// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package shared

import (
	"fmt"
	"slices"
	"strings"

	"github.com/codesphere-cloud/cs-go/api"
	"github.com/spf13/cobra"
)

// The generated client types these as plain strings although the spec defines them as enums.
var (
	roleMappingResourceTypes = []string{"organization", "resource_group", "workspace"}
	roleMappingRelations     = []string{"owner", "member", "admin", "editor", "viewer"}
)

func AddRoleMappingFlags(cmd *cobra.Command, mapping *api.RoleMappingArgs) {
	AddClaimFlags(cmd, &mapping.ClaimKey, &mapping.ClaimValue)
	cmd.Flags().StringVar(&mapping.ResourceType, "resource-type", "", fmt.Sprintf("Resource type (%s)", strings.Join(roleMappingResourceTypes, ", ")))
	_ = cmd.MarkFlagRequired("resource-type")
	cmd.Flags().StringVar(&mapping.ResourceId, "resource-id", "", "ID of the resource the role applies to")
	_ = cmd.MarkFlagRequired("resource-id")
	cmd.Flags().StringVar(&mapping.Relation, "relation", "", fmt.Sprintf("Role granted on the resource (%s)", strings.Join(roleMappingRelations, ", ")))
	_ = cmd.MarkFlagRequired("relation")
}

func ValidateRoleMapping(mapping api.RoleMappingArgs) error {
	if err := ValidateClaim(mapping.ClaimKey, mapping.ClaimValue); err != nil {
		return err
	}
	if !slices.Contains(roleMappingResourceTypes, mapping.ResourceType) {
		return fmt.Errorf("invalid resource type %q: must be one of %s", mapping.ResourceType, strings.Join(roleMappingResourceTypes, ", "))
	}
	if strings.TrimSpace(mapping.ResourceId) == "" {
		return fmt.Errorf("resource ID cannot be empty")
	}
	if !slices.Contains(roleMappingRelations, mapping.Relation) {
		return fmt.Errorf("invalid relation %q: must be one of %s", mapping.Relation, strings.Join(roleMappingRelations, ", "))
	}
	return nil
}
