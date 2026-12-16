// Copyright 2026 Defense Unicorns
// SPDX-License-Identifier: AGPL-3.0-or-later OR LicenseRef-Defense-Unicorns-Commercial

// Package cmd supplies the K9s command symbols imported by embedded Zarf.
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// Zarf reads rootCmd via go:linkname to copy its flags onto tools monitor.
// The stub deliberately exposes no K9s flags.
var rootCmd = &cobra.Command{}

// Execute reports that K9s is unsupported and exits nonzero, as the K9s CLI
// entry point does on error.
func Execute() {
	fmt.Fprintln(os.Stderr, "K9s is not supported by the UDS provider; use standalone K9s or K9s provided by Zarf or UDS CLI instead")
	os.Exit(1)
}
