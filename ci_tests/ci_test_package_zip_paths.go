// Copyright (C) 2025 The Android Open Source Project
// SPDX-License-Identifier: Apache-2.0

package ci_tests

import "strings"

// relativeProductInstallPath selects device files to stage in the test package.
// Host tools are dependencies but are not installed inside productOut.
func relativeProductInstallPath(installedFile, productOut string) (string, bool) {
	return strings.CutPrefix(installedFile, productOut+"/")
}
