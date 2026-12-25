// Copyright 2026 Zyvor AI Labs · https://zyvor.dev
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package manifest

import (
	"encoding/json"

	"gopkg.in/yaml.v3"
)

// Manifests written by earlier releases record the producer version under
// "hypersdk_version". It is read into TransivaVersion and never written.

// UnmarshalJSON implements json.Unmarshaler.
func (m *ManifestMetadata) UnmarshalJSON(data []byte) error {
	type plain ManifestMetadata
	v := struct {
		*plain
		Legacy string `json:"hypersdk_version"`
	}{plain: (*plain)(m)}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	if m.TransivaVersion == "" {
		m.TransivaVersion = v.Legacy
	}
	return nil
}

// UnmarshalYAML implements yaml.Unmarshaler.
func (m *ManifestMetadata) UnmarshalYAML(node *yaml.Node) error {
	type plain ManifestMetadata
	if err := node.Decode((*plain)(m)); err != nil {
		return err
	}
	var v struct {
		Legacy string `yaml:"hypersdk_version"`
	}
	if err := node.Decode(&v); err != nil {
		return err
	}
	if m.TransivaVersion == "" {
		m.TransivaVersion = v.Legacy
	}
	return nil
}
