package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestDemoMatchesFile(t *testing.T) {
	cmd := exec.Command("go", "run", ".")
	cmd.Dir = "."
	raw, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go run .: %v\n%s", err, raw)
	}
	want, err := os.ReadFile("../../demo.txt")
	if err != nil {
		t.Fatal(err)
	}
	got := strings.TrimSpace(string(raw))
	wantText := strings.TrimSpace(string(want))
	if got != wantText {
		t.Fatalf("demo output differs\n--- want ---\n%s\n--- got ---\n%s", wantText, got)
	}
}
