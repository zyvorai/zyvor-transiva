// Copyright 2026 Zyvor AI Labs · https://zyvor.dev
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package envcompat

import "testing"

func TestGetenv(t *testing.T) {
	t.Setenv("TRANSIVA_X_DIR", "")
	t.Setenv(legacyPrefix+"X_DIR", "/old")
	if got := Getenv("X_DIR"); got != "/old" {
		t.Errorf("legacy fallback: got %q", got)
	}
	t.Setenv("TRANSIVA_X_DIR", "/new")
	if got := Getenv("X_DIR"); got != "/new" {
		t.Errorf("new name must win: got %q", got)
	}
}
