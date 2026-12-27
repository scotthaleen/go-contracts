package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestConventions(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), analyzer, "./cases", "./edges")
}

// Exercise the go vet driver too: it supplies module metadata and forwards
// analyzer flags differently from analysistest.
func TestVetTool(t *testing.T) {
	checker := filepath.Join(t.TempDir(), "go-contracts.exe")
	if out, err := exec.Command("go", "build", "-o", checker, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	for _, tc := range []struct {
		name             string
		flags            []string
		starts, handlers int
		invalid          bool
	}{
		{"default", nil, 0, 0, false},
		{"local", []string{"-lifecycle=internal/app"}, 1, 1, false},
		{"only handlers", []string{"-lifecycle=internal/app", "-app001=false"}, 0, 1, false},
		{"only startup", []string{"-lifecycle=internal/app", "-app002=false"}, 1, 0, false},
		{"disabled", []string{"-lifecycle=internal/app", "-app001=false", "-app002=false"}, 0, 0, false},
		{"wildcard", []string{"-lifecycle=internal/app/..."}, 0, 0, true},
		{"relative", []string{"-lifecycle=./internal/app"}, 0, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{"vet", "-vettool=" + checker}, tc.flags...)
			cmd := exec.Command("go", append(args, "./local", "./other")...)
			cmd.Dir = analysistest.TestData()
			out, err := cmd.CombinedOutput()
			text := string(out)
			if (err != nil) != (tc.invalid || tc.starts+tc.handlers > 0) ||
				strings.Contains(text, "invalid lifecycle import path") != tc.invalid ||
				strings.Count(text, "APP001:") != tc.starts || strings.Count(text, "APP002:") != tc.handlers {
				t.Fatalf("vet: %v\n%s", err, out)
			}
		})
	}
}

func TestLocalLifecycle(t *testing.T) {
	for _, p := range []string{"internal/app", "example.com/checkcases/internal/app"} {
		t.Run(p, func(t *testing.T) {
			a := newAnalyzer()
			if err := a.Flags.Set("lifecycle", p); err != nil {
				t.Fatal(err)
			}
			analysistest.Run(t, analysistest.TestData(), a, "./local", "./cases", "./other")
		})
	}
}
