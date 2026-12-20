package main

import "testing"

func TestRevisionGoesIntoTheProject(t *testing.T) {
	if r := revisionOf([]byte(`{"name":"x"}`)); r != 0 {
		t.Fatalf("a project of an older builder: %d", r)
	}
	p := withRevision([]byte(`{"name":"x"}`))
	if r := revisionOf(p); r != buildRevision {
		t.Fatalf("revision %d in %s", r, p)
	}
	if string(withRevision(nil)) != "" || string(withRevision([]byte("kein json"))) != "kein json" {
		t.Fatal("no project or a broken one is left as it is")
	}
}
