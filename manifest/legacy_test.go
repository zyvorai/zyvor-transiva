// Copyright 2026 Zyvor AI Labs · https://zyvor.dev
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package manifest

import (
	"encoding/json"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestLegacyProducerVersion(t *testing.T) {
	var fromJSON, fromYAML ManifestMetadata
	if err := json.Unmarshal([]byte(`{"hypersdk_version":"0.1.0","job_id":"j"}`), &fromJSON); err != nil {
		t.Fatal(err)
	}
	if err := yaml.Unmarshal([]byte("hypersdk_version: 0.1.0\njob_id: j\n"), &fromYAML); err != nil {
		t.Fatal(err)
	}
	for _, m := range []ManifestMetadata{fromJSON, fromYAML} {
		if m.TransivaVersion != "0.1.0" || m.JobID != "j" {
			t.Errorf("legacy manifest not read: %+v", m)
		}
	}
	out, err := json.Marshal(fromJSON)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `"transiva_version":"0.1.0"`) || strings.Contains(string(out), "hypersdk") {
		t.Errorf("unexpected output: %s", out)
	}
}
