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
	for _, f := range []string{"../builder/teilen_test.js", "../builder/uebersetzen_test.js"} {
		out, err := exec.Command(node, f).CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", f, err, out)
		}
	}
}
