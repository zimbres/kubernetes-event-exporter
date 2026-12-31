package main

import (
	"os"
	"strings"
	"testing"
)

func TestBuildToolchainsMatchModule(t *testing.T) {
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	_, directive, ok := strings.Cut(read("go.mod"), "\ngo ")
	if !ok {
		t.Fatal("missing Go directive")
	}
	version, _, _ := strings.Cut(directive, "\n")
	if !strings.Contains(read("Dockerfile"), "FROM golang:"+strings.TrimSpace(version)+" ") {
		t.Errorf("Docker builder should use Go %s", version)
	}
	if !strings.Contains(read(".github/workflows/test.yml"), "go-version-file: go.mod") {
		t.Error("CI should read the Go version from go.mod")
	}
}
