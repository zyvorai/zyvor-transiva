// Copyright 2026 Zyvor AI Labs · https://zyvor.dev
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package config

import (
	"log"
	"time"

	"gopkg.in/yaml.v3"
)

// legacyKeys are the run-together spellings that earlier releases accepted
// because the fields had no yaml tags.
type legacyKeys struct {
	VCenterURL      *string               `yaml:"vcenterurl"`
	DownloadWorkers *int                  `yaml:"downloadworkers"`
	ChunkSize       *int64                `yaml:"chunksize"`
	RetryAttempts   *int                  `yaml:"retryattempts"`
	RetryDelay      *time.Duration        `yaml:"retrydelay"`
	LogLevel        *string               `yaml:"loglevel"`
	ProgressStyle   *string               `yaml:"progressstyle"`
	ShowETA         *bool                 `yaml:"showeta"`
	RefreshRate     *time.Duration        `yaml:"refreshrate"`
	DaemonAddr      *string               `yaml:"daemonaddr"`
	ConnectionPool  *ConnectionPoolConfig `yaml:"connectionpool"`
}

// applyLegacyKeys copies deprecated spellings into cfg. A documented key, when
// also present, wins.
func applyLegacyKeys(data []byte, cfg *Config) error {
	var old legacyKeys
	if err := yaml.Unmarshal(data, &old); err != nil {
		return err
	}
	var present map[string]yaml.Node
	if err := yaml.Unmarshal(data, &present); err != nil {
		return err
	}
	legacy(present, "vcenterurl", "vcenter_url", old.VCenterURL, &cfg.VCenterURL)
	legacy(present, "downloadworkers", "download_workers", old.DownloadWorkers, &cfg.DownloadWorkers)
	legacy(present, "chunksize", "chunk_size", old.ChunkSize, &cfg.ChunkSize)
	legacy(present, "retryattempts", "retry_attempts", old.RetryAttempts, &cfg.RetryAttempts)
	legacy(present, "retrydelay", "retry_delay", old.RetryDelay, &cfg.RetryDelay)
	legacy(present, "loglevel", "log_level", old.LogLevel, &cfg.LogLevel)
	legacy(present, "progressstyle", "progress_style", old.ProgressStyle, &cfg.ProgressStyle)
	legacy(present, "showeta", "show_eta", old.ShowETA, &cfg.ShowETA)
	legacy(present, "refreshrate", "refresh_rate", old.RefreshRate, &cfg.RefreshRate)
	legacy(present, "daemonaddr", "daemon_addr", old.DaemonAddr, &cfg.DaemonAddr)
	if old.ConnectionPool != nil {
		legacy(present, "connectionpool", "connection_pool", &old.ConnectionPool, &cfg.ConnectionPool)
	}
	return nil
}

func legacy[T any](present map[string]yaml.Node, oldKey, newKey string, value *T, dst *T) {
	if value == nil {
		return
	}
	if _, ok := present[newKey]; ok {
		return
	}
	log.Printf("warning: config key %q is deprecated, use %q", oldKey, newKey)
	*dst = *value
}
