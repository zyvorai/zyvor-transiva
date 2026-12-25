// Copyright 2026 Zyvor AI Labs · https://zyvor.dev
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package dashboard

import (
	"embed"
	"io/fs"
	"os"
	"path/filepath"
)

//go:embed all:static-react
var reactBuild embed.FS

// ReactFS returns the React dashboard. A build found in the working directory
// takes precedence over the one compiled into the binary.
func ReactFS() fs.FS {
	dir := filepath.Join("daemon", "dashboard", "static-react")
	if _, err := os.Stat(filepath.Join(dir, "index.html")); err == nil {
		return os.DirFS(dir)
	}
	sub, err := fs.Sub(reactBuild, "static-react")
	if err != nil {
		panic(err) // the path is fixed at compile time
	}
	return sub
}
