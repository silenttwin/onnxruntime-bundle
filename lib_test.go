package onnxruntime

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestExtract(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, libName)
	hashFile := dest + hashFileSuffix

	got, err := Extract(dir)
	if err != nil {
		t.Fatalf("first Extract: %v", err)
	}
	if got != dest {
		t.Fatalf("Extract returned %q, want %q", got, dest)
	}
	first, err := os.Stat(dest)
	if err != nil {
		t.Fatalf("stat library: %v", err)
	}
	if sum, err := os.ReadFile(hashFile); err != nil {
		t.Fatalf("read hash file: %v", err)
	} else if string(sum) != libSum {
		t.Errorf("hash file = %q, want %q", sum, libSum)
	}

	if _, err := Extract(dir); err != nil {
		t.Fatalf("second Extract: %v", err)
	}
	second, err := os.Stat(dest)
	if err != nil {
		t.Fatalf("stat library: %v", err)
	}
	if !os.SameFile(first, second) {
		t.Error("cache hit re-extracted the library")
	}

	if err := os.WriteFile(hashFile, []byte("0000000000000000"), 0o644); err != nil {
		t.Fatalf("write stale hash file: %v", err)
	}
	before, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("read library: %v", err)
	}
	if _, err := Extract(dir); err != nil {
		t.Fatalf("Extract after stale hash file: %v", err)
	}
	third, err := os.Stat(dest)
	if err != nil {
		t.Fatalf("stat library: %v", err)
	}
	if os.SameFile(first, third) {
		t.Error("stale hash file did not force re-extraction")
	}
	after, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("read library: %v", err)
	}
	if !bytes.Equal(before, after) {
		t.Error("re-extraction produced different bytes")
	}
	if sum, err := os.ReadFile(hashFile); err != nil {
		t.Fatalf("read hash file after re-extract: %v", err)
	} else if string(sum) != libSum {
		t.Errorf("hash file after re-extract = %q, want %q", sum, libSum)
	}

	if err := os.Remove(hashFile); err != nil {
		t.Fatalf("remove hash file: %v", err)
	}
	if err := os.WriteFile(dest, []byte("not the embedded library"), 0o644); err != nil {
		t.Fatalf("write foreign file: %v", err)
	}
	if _, err := Extract(dir); err != nil {
		t.Fatalf("Extract with missing hash file: %v", err)
	}
	content, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("read library: %v", err)
	}
	if !bytes.Equal(content, after) {
		t.Error("library without a hash file was not replaced by extraction")
	}
	if sum, err := os.ReadFile(hashFile); err != nil {
		t.Errorf("read hash file after extract: %v", err)
	} else if string(sum) != libSum {
		t.Errorf("hash file after extract = %q, want %q", sum, libSum)
	}
}
