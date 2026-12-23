package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDotEnv(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	content := "# comment\nERRANDLY_TEST_A=one\nERRANDLY_TEST_B = \"two\"\nnot a line\nERRANDLY_TEST_C=from-file\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ERRANDLY_TEST_C", "from-env")
	loadDotEnv(path)
	defer os.Unsetenv("ERRANDLY_TEST_A")
	defer os.Unsetenv("ERRANDLY_TEST_B")

	if os.Getenv("ERRANDLY_TEST_A") != "one" || os.Getenv("ERRANDLY_TEST_B") != "two" {
		t.Errorf("values not loaded: %q %q", os.Getenv("ERRANDLY_TEST_A"), os.Getenv("ERRANDLY_TEST_B"))
	}
	if os.Getenv("ERRANDLY_TEST_C") != "from-env" {
		t.Error("an existing environment variable was overwritten")
	}
}
