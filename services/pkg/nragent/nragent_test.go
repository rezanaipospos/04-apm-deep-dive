package nragent

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLicenseKeyPrefersSecretFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "newrelic_license_key")
	const secret = "abcdefghijklmnopqrstuvwxyz1234567890ABCD"
	if err := os.WriteFile(path, []byte(secret+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	prev := licenseSecretPath
	licenseSecretPath = path
	t.Cleanup(func() { licenseSecretPath = prev })
	t.Setenv("NEW_RELIC_LICENSE_KEY", "env-value-should-not-be-used-here!!!!")

	got := licenseKey()
	if got != secret {
		t.Fatalf("licenseKey() = %q, want secret file value", got)
	}
	if len(got) != 40 {
		t.Fatalf("len(licenseKey()) = %d, want 40", len(got))
	}
}

func TestLicenseKeyFallsBackToEnv(t *testing.T) {
	prev := licenseSecretPath
	licenseSecretPath = filepath.Join(t.TempDir(), "missing")
	t.Cleanup(func() { licenseSecretPath = prev })
	t.Setenv("NEW_RELIC_LICENSE_KEY", "  abcdefghijklmnopqrstuvwxyz1234567890WXYZ  ")

	got := licenseKey()
	if got != "abcdefghijklmnopqrstuvwxyz1234567890WXYZ" {
		t.Fatalf("licenseKey() = %q, want trimmed env value", got)
	}
}
