package identitytest

import "github.com/tohaua/terraform-provider-silo/silo/internal/testenv"

// The test environment exports SILO_* names; the tests read MINIO_* ones.
func init() {
	if err := testenv.MirrorSiloEnv(); err != nil {
		panic(err)
	}
}
