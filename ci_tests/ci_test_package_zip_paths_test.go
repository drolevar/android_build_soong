// Copyright (C) 2026 Andrij Abyzov
// SPDX-License-Identifier: Apache-2.0

package ci_tests

import "testing"

func TestRelativeProductInstallPath(t *testing.T) {
	for _, test := range []struct {
		name, installed, product, want string
		accepted                       bool
	}{
		{"default device", "out/target/product/blanc/system/bin/init", "out/target/product/blanc", "system/bin/init", true},
		{"default host", "out/host/linux-x86/bin/perfetto_trace_processor_shell", "out/target/product/blanc", "", false},
		{"absolute device", "/build/output/target/product/blanc/system/bin/init", "/build/output/target/product/blanc", "system/bin/init", true},
		{"absolute host", "/build/output/host/linux-x86/bin/perfetto_trace_processor_shell", "/build/output/target/product/blanc", "", false},
		{"custom relative host", "build-output/host/linux-x86/bin/perfetto_trace_processor_shell", "build-output/target/product/blanc", "", false},
		{"sibling product", "/build/output/target/product/blanc-other/system/bin/init", "/build/output/target/product/blanc", "", false},
		{"device path beginning out", "out/target/product/blanc/output/data", "out/target/product/blanc", "output/data", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, accepted := relativeProductInstallPath(test.installed, test.product)
			if accepted != test.accepted || (accepted && got != test.want) {
				t.Fatalf("got (%q, %t), want (%q, %t)", got, accepted, test.want, test.accepted)
			}
		})
	}
}
