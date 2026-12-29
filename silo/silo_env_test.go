package silo

import (
	"os"

	"github.com/tohaua/terraform-provider-silo/silo/internal/testenv"
)

// The test environment exports SILO_* names; the tests read MINIO_* ones.
func init() {
	if err := testenv.MirrorSiloEnv(); err != nil {
		panic(err)
	}
}

// testAccRootUser returns the root user of the primary test server. Tests that
// attach a service account to the root user need its name, which the test
// stack sets, not the tests.
func testAccRootUser() string {
	return os.Getenv("MINIO_USER")
}
