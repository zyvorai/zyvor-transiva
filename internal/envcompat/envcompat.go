// Copyright 2026 Zyvor AI Labs · https://zyvor.dev
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Package envcompat reads TRANSIVA_* environment variables while still honouring
// the names used by earlier releases.
package envcompat

import (
	"log"
	"os"
)

// legacyPrefix is the environment prefix used before the product was renamed.
const legacyPrefix = "HYPERSDK_"

// Getenv returns TRANSIVA_<name>. If that is unset it falls back to the
// deprecated legacy variable and logs a warning.
func Getenv(name string) string {
	if v := os.Getenv("TRANSIVA_" + name); v != "" {
		return v
	}
	v := os.Getenv(legacyPrefix + name)
	if v != "" {
		log.Printf("warning: %s%s is deprecated, set TRANSIVA_%s instead", legacyPrefix, name, name)
	}
	return v
}
