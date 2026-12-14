// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package shared

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

func AddClaimFlags(cmd *cobra.Command, key, value *string) {
	cmd.Flags().StringVar(key, "claim-key", "", "Identity provider claim key, e.g. groups")
	_ = cmd.MarkFlagRequired("claim-key")
	cmd.Flags().StringVar(value, "claim-value", "", "Identity provider claim value, e.g. developers")
	_ = cmd.MarkFlagRequired("claim-value")
}

func ValidateClaim(key, value string) error {
	if strings.TrimSpace(key) == "" {
		return fmt.Errorf("claim key cannot be empty")
	}
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("claim value cannot be empty")
	}
	return nil
}
