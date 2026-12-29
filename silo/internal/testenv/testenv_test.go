package testenv

import (
	"os"
	"testing"
)

func TestMirrorName(t *testing.T) {
	cases := []struct {
		name   string
		want   string
		wantOK bool
	}{
		{"SILO_ENDPOINT", "MINIO_ENDPOINT", true},
		{"SECOND_SILO_USER", "SECOND_MINIO_USER", true},
		{"KMS_SILO_ENABLE_HTTPS", "KMS_MINIO_ENABLE_HTTPS", true},
		{"SILO_LDAP_TEST_USER_DN", "MINIO_LDAP_TEST_USER_DN", true},
		{"MINIO_ENDPOINT", "", false},
		{"TF_ACC", "", false},
		{"SILOS_ENDPOINT", "", false},
		{"SECOND_SILO", "", false},
	}
	for _, c := range cases {
		got, ok := MirrorName(c.name)
		if got != c.want || ok != c.wantOK {
			t.Errorf("MirrorName(%q) = %q, %v; want %q, %v", c.name, got, ok, c.want, c.wantOK)
		}
	}
}

func TestMirrorSiloEnv(t *testing.T) {
	t.Setenv("THIRD_SILO_ENDPOINT", "thirdsilo:9000")
	t.Setenv("FOURTH_SILO_ENDPOINT", "fourthsilo:9000")
	t.Setenv("FOURTH_MINIO_ENDPOINT", "explicit:9000")
	// t.Setenv restores the variable after the test; unset it for the test.
	t.Setenv("THIRD_MINIO_ENDPOINT", "")
	if err := os.Unsetenv("THIRD_MINIO_ENDPOINT"); err != nil {
		t.Fatal(err)
	}

	if err := MirrorSiloEnv(); err != nil {
		t.Fatal(err)
	}

	if got := os.Getenv("THIRD_MINIO_ENDPOINT"); got != "thirdsilo:9000" {
		t.Errorf("THIRD_MINIO_ENDPOINT = %q, want the mirrored thirdsilo:9000", got)
	}
	if got := os.Getenv("FOURTH_MINIO_ENDPOINT"); got != "explicit:9000" {
		t.Errorf("FOURTH_MINIO_ENDPOINT = %q, want the explicit value kept", got)
	}
}
