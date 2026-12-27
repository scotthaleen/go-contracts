package main

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestConventions(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), analyzer, "./cases")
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
