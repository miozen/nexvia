package main

import (
	"os"
	"testing"
)

func TestG4CoreProbes(t *testing.T) {
	dir, err := os.MkdirTemp("", "nexvia_g4_test_")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	checks := []CheckResult{
		runT0403(dir),
		runT0404(dir, ""),
		runT0405(dir),
		runT0406(),
		runT0407(),
		runT0408(),
		runT0413(),
	}
	for _, c := range checks {
		if c.Status != "PASS" {
			t.Errorf("%s failed: %+v", c.ID, c.Evidence)
		}
	}
}
