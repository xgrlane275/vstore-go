package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunPutAndQuery(t *testing.T) {
	dir := t.TempDir()
	storePath := filepath.Join(dir, "vectors.jsonl")
	aPath := filepath.Join(dir, "a.json")
	bPath := filepath.Join(dir, "b.json")
	if err := os.WriteFile(aPath, []byte("[1,0,0]"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bPath, []byte("[0.9,0.1,0]"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"--file", storePath, "put", "a", aPath}, &out, &errOut); code != 0 {
		t.Fatalf("put a: code=%d stderr=%s", code, errOut.String())
	}
	if code := run([]string{"--file", storePath, "put", "b", bPath}, &out, &errOut); code != 0 {
		t.Fatalf("put b: code=%d stderr=%s", code, errOut.String())
	}
	out.Reset()
	errOut.Reset()
	code := run([]string{"--file", storePath, "--limit", "1", "query", aPath}, &out, &errOut)
	if code != 0 {
		t.Fatalf("query: code=%d stderr=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "a 1.0000") {
		t.Fatalf("query output = %q", out.String())
	}
}

func TestRunErrors(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run(nil, &out, &errOut); code != 2 {
		t.Fatalf("empty args code = %d, want 2", code)
	}
	if code := run([]string{"put", "only-id"}, &out, &errOut); code != 2 {
		t.Fatalf("bad put code = %d, want 2", code)
	}
}
