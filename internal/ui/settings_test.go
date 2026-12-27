package ui

import (
	"testing"
)

func TestParseShellsList(t *testing.T) {
	input := `
# /etc/shells: valid login shells
/bin/sh
/bin/bash
  /usr/bin/zsh  

# comment
/usr/bin/fish
`
	got := parseShellsList(input)
	want := []string{"/bin/sh", "/bin/bash", "/usr/bin/zsh", "/usr/bin/fish"}
	if len(got) != len(want) {
		t.Fatalf("parseShellsList len=%d, want %d (%v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("parseShellsList[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestDiscoverAvailableShells(t *testing.T) {
	shells := DiscoverAvailableShells("/custom/my-shell")
	if len(shells) < 2 {
		t.Fatalf("expected at least default + 1 shell, got %v", shells)
	}
	if shells[0] != "" {
		t.Fatalf("expected first option to be empty default ($SHELL), got %q", shells[0])
	}
	foundCustom := false
	for _, s := range shells {
		if s == "/custom/my-shell" {
			foundCustom = true
			break
		}
	}
	if !foundCustom {
		t.Fatalf("expected custom configured shell to be preserved in %v", shells)
	}
}
