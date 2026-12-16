package main

import (
	"debug/buildinfo"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestVersionFlag(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "forbidigo.exe")
	build := exec.CommandContext(t.Context(), "go", "build", "-o", binary, ".")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build forbidigo: %v\n%s", err, output)
	}

	info, err := buildinfo.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}

	command := exec.CommandContext(t.Context(), binary, "--version", "[")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("run forbidigo --version: %v\n%s", err, output)
	}
	if want := info.Main.Version + "\n"; string(output) != want {
		t.Errorf("version output = %q, want %q", output, want)
	}
}
