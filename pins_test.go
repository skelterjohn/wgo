package main

import (
	"bytes"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestRestoreInvalidConfig(t *testing.T) {
	if os.Getenv("WGO_TEST_RESTORE") == "1" {
		os.Args = []string{"wgo", "restore"}
		main()
		return
	}

	root, err := ioutil.TempDir("", "wgo-restore")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(root)
	dir := filepath.Join(root, ConfigDirName)
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := ioutil.WriteFile(filepath.Join(dir, "vendor.json"), []byte("{bad json"), 0644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestRestoreInvalidConfig$")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "WGO_TEST_RESTORE=1")
	out, err := cmd.CombinedOutput()
	if _, ok := err.(*exec.ExitError); !ok || !bytes.Contains(out, []byte("invalid character")) {
		t.Fatalf("expected restore to fail with a diagnostic, got %v, output %q", err, out)
	}
}
