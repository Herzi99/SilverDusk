package main

// The scene packages of the Story builder (builder/teilen.js) are made and
// read in the page; their test runs in node when it is installed.

import (
	"os/exec"
	"testing"
)

func TestSzenenPaketJS(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	out, err := exec.Command(node, "../builder/teilen_test.js").CombinedOutput()
	if err != nil {
		t.Fatalf("builder/teilen_test.js: %v\n%s", err, out)
	}
}
