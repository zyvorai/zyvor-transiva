// Copyright 2026 Zyvor AI Labs · https://zyvor.dev
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func load(t *testing.T, body string) *Config {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := FromFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestDocumentedKeysAreRead(t *testing.T) {
	cfg := load(t, `
vcenter_url: https://vc.example.com/sdk
download_workers: 7
daemon_addr: 0.0.0.0:9999
chunk_size: 1024
retry_attempts: 9
retry_delay: 2s
log_level: debug
progress_style: quiet
show_eta: false
refresh_rate: 250ms
connection_pool:
  enabled: true
`)
	if cfg.VCenterURL != "https://vc.example.com/sdk" || cfg.DownloadWorkers != 7 || cfg.DaemonAddr != "0.0.0.0:9999" ||
		cfg.ChunkSize != 1024 || cfg.RetryAttempts != 9 || cfg.RetryDelay != 2*time.Second || cfg.LogLevel != "debug" ||
		cfg.ProgressStyle != "quiet" || cfg.ShowETA || cfg.RefreshRate != 250*time.Millisecond || !cfg.ConnectionPool.Enabled {
		t.Errorf("documented keys ignored: %+v", cfg)
	}
}

func TestLegacyKeys(t *testing.T) {
	cfg := load(t, "vcenterurl: https://old/sdk\ndaemonaddr: 1.2.3.4:1\ndownloadworkers: 4\ndownload_workers: 5\n")
	if cfg.VCenterURL != "https://old/sdk" || cfg.DaemonAddr != "1.2.3.4:1" || cfg.DownloadWorkers != 5 {
		t.Errorf("legacy keys: %+v", cfg)
	}
	if !cfg.ShowETA {
		t.Error("ShowETA should default to true")
	}
}

func TestExampleConfigLoads(t *testing.T) {
	cfg, err := FromFile("../config.example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.VCenterURL == "" || cfg.DaemonAddr != "0.0.0.0:8080" {
		t.Errorf("example keys not read: %q %q", cfg.VCenterURL, cfg.DaemonAddr)
	}
}
