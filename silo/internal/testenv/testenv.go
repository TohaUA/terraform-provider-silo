// Package testenv lets the acceptance tests be configured with SILO_* names.
//
// The tests are kept in step with upstream terraform-provider-minio and read
// MINIO_* variables (MINIO_ENDPOINT, SECOND_MINIO_USER, MINIO_LDAP_ENABLED).
// The fork's test environment exports the SILO_* spelling of each, and
// MirrorSiloEnv copies them over so the upstream test code needs no edits.
package testenv

import (
	"fmt"
	"os"
	"strings"
)

// MirrorName returns the MINIO_* name a SILO_* test variable stands for, and
// false when name is not one: SILO_ENDPOINT gives MINIO_ENDPOINT and
// SECOND_SILO_USER gives SECOND_MINIO_USER.
func MirrorName(name string) (string, bool) {
	if strings.HasPrefix(name, "SILO_") {
		return "MINIO_" + strings.TrimPrefix(name, "SILO_"), true
	}
	if i := strings.Index(name, "_SILO_"); i >= 0 {
		return name[:i] + "_MINIO_" + name[i+len("_SILO_"):], true
	}
	return "", false
}

// MirrorSiloEnv sets, for every SILO_* variable in the environment, the
// MINIO_* variable of the same meaning, unless that one is already set.
func MirrorSiloEnv() error {
	for _, kv := range os.Environ() {
		name, value, _ := strings.Cut(kv, "=")
		target, ok := MirrorName(name)
		if !ok {
			continue
		}
		if _, set := os.LookupEnv(target); set {
			continue
		}
		if err := os.Setenv(target, value); err != nil {
			return fmt.Errorf("mirroring %s to %s: %w", name, target, err)
		}
	}
	return nil
}
