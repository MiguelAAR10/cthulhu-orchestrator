package internal_test

import (
	"go/version"
	"os"
	"runtime"
	"strings"
	"testing"
)

// minToolchain is the oldest Go without known reachable vulnerabilities in the standard library
// orq uses (govulncheck, 2026-12-25: http.ReadRequest in sandbox/red.go, html/template, os.Root).
// Go 1.25 is out of support: its last patch, go1.25.14, still has 18 of them.
const minToolchain = "go1.26.12"

// The binary must be built with a toolchain at least as new as minToolchain, and go.mod must ask
// for it, so GOTOOLCHAIN=auto and actions/setup-go pick it.
func TestToolchainSinVulnerabilidadesConocidas(t *testing.T) {
	if v := runtime.Version(); version.Compare(v, minToolchain) < 0 {
		t.Fatalf("built with %s; use %s or later (go.mod toolchain line)", v, minToolchain)
	}
	raw, err := os.ReadFile("../go.mod")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if v, ok := strings.CutPrefix(strings.TrimSpace(line), "toolchain "); ok {
			if version.Compare(v, minToolchain) < 0 {
				t.Fatalf("go.mod: toolchain %s; use %s or later", v, minToolchain)
			}
			return
		}
	}
	t.Fatalf("go.mod has no toolchain line: CI would build with the newest patch of the go line, which may be vulnerable")
}
