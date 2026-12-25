// Copyright 2026 Zyvor AI Labs · https://zyvor.dev
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package dashboard

import (
	"io/fs"
	"testing"
)

func TestReactFSEmbedded(t *testing.T) {
	t.Chdir(t.TempDir())
	if _, err := fs.Stat(ReactFS(), "index.html"); err != nil {
		t.Fatalf("dashboard not embedded: %v", err)
	}
}
