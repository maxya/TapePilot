package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestQualificationEvidenceRejectsAncestorAliases(t *testing.T) {
	var output bytes.Buffer
	// Copy the template into a realpath-resolved temp directory so the test does
	// not depend on whether the repository checkout traverses a symlinked parent.
	raw, err := os.ReadFile(filepath.Join("..", "..", "docs", "hardware", "record-template.json"))
	if err != nil {
		t.Fatal(err)
	}
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	realDir := filepath.Join(base, "real")
	if err = os.Mkdir(realDir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(realDir, "record-template.json")
	if err = os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	// Ordinary regular input remains supported. A pending record emits the
	// assessment while returning an error because qualification is incomplete.
	if err := checkQualification(path, &output); err == nil || output.Len() == 0 {
		t.Fatal("pending template did not emit a blocked assessment", err)
	}
	alias := filepath.Join(base, "evidence-alias")
	if err = os.Symlink(realDir, alias); err != nil {
		t.Fatal(err)
	}
	output.Reset()
	if err = checkQualification(filepath.Join(alias, filepath.Base(path)), &output); err == nil || output.Len() != 0 {
		t.Fatal("aliased evidence reached assessment", err)
	}
}
