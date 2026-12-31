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
	mod := read("go.mod")
	dockerfile := read("Dockerfile")
	_, directive, ok := strings.Cut(mod, "\ngo ")
	if !ok {
		t.Fatal("missing Go directive")
	}
	version, _, _ := strings.Cut(directive, "\n")
	if !strings.Contains(dockerfile, "FROM golang:"+strings.TrimSpace(version)+" ") {
		t.Errorf("Docker builder should use Go %s", version)
	}
	module, _, _ := strings.Cut(mod, "\n")
	path := strings.TrimSpace(strings.TrimPrefix(module, "module "))
	if !strings.Contains(dockerfile, "ENV PKG="+path+"/pkg") {
		t.Errorf("Docker linker should use the local module %s", path)
	}
}
