package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFingerprintSeesSceneAndResources(t *testing.T) {
	dir := t.TempDir()
	scene := filepath.Join(dir, "app.qml")
	if err := os.WriteFile(scene, []byte("Window {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	first := fingerprint(scene)

	future := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(scene, future, future); err != nil {
		t.Fatal(err)
	}
	if got := fingerprint(scene); got == first {
		t.Fatalf("scene mtime change not detected: %q", got)
	}

	if err := os.MkdirAll(filepath.Join(dir, "resources"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "resources", "logo.svg"), []byte("<svg/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	before := fingerprint(scene)
	if err := os.Chtimes(filepath.Join(dir, "resources", "logo.svg"), future.Add(time.Second), future.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if got := fingerprint(scene); got == before {
		t.Fatalf("resource change not detected: %q", got)
	}
}
