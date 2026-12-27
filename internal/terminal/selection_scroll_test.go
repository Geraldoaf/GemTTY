package terminal

import (
	"fmt"
	"gemtty/internal/vt"
	"strings"
	"testing"
)

func TestSelectionAcrossScrollbackWhileScrolling(t *testing.T) {
	inst := &Instance{
		VT:     vt.New(20, 4),
		Cols:   20,
		Rows:   4,
		imgMgr: newImageManager(),
	}

	// Write 8 lines into a 4-row terminal so lines 1..4 scroll into scrollback
	// and lines 5..8 remain in the visible viewport.
	for i := 1; i <= 8; i++ {
		if i < 8 {
			inst.writeVT([]byte(fmt.Sprintf("line-%d\r\n", i)))
		} else {
			inst.writeVT([]byte(fmt.Sprintf("line-%d", i)))
		}
	}

	if inst.ScrollbackLen() < 4 {
		t.Fatalf("expected at least 4 scrollback lines, got %d", inst.ScrollbackLen())
	}

	// Start selecting at bottom visible row (line-8, col 5)
	inst.StartSelection(5, 3, 1)
	// Scroll up 4 lines into scrollback while still dragging
	inst.ScrollLines(4)
	// Update selection endpoint at top visible row (line-4, col 0)
	inst.UpdateSelection(0, 0)
	inst.FinishSelection()

	got := inst.SelectedText()
	wantLines := []string{"line-4", "line-5", "line-6", "line-7", "line-8"}
	for _, want := range wantLines {
		if !strings.Contains(got, want) {
			t.Fatalf("expected SelectedText() to contain %q, got:\n%s", want, got)
		}
	}
}

func TestClearCommandClearsScrollbackEndToEnd(t *testing.T) {
	inst := &Instance{
		VT:     vt.New(20, 4),
		Cols:   20,
		Rows:   4,
		imgMgr: newImageManager(),
	}
	inst.attachVTCallbacks()

	for i := 1; i <= 8; i++ {
		inst.writeVT([]byte(fmt.Sprintf("line-%d\r\n", i)))
	}
	if inst.ScrollbackLen() == 0 {
		t.Fatal("expected non-empty scrollback before clear")
	}
	inst.ScrollLines(3)
	inst.StartSelection(0, 0, 1)
	inst.UpdateSelection(4, 1)

	// Standard `clear` sequence: CUP home + ED 2 + ED 3
	inst.writeVT([]byte("\x1b[H\x1b[2J\x1b[3J"))

	if inst.ScrollbackLen() != 0 {
		t.Fatalf("expected scrollback to be cleared, got %d lines", inst.ScrollbackLen())
	}
	if inst.ScrollOffset() != 0 {
		t.Fatalf("expected scrollOffset to be 0, got %d", inst.ScrollOffset())
	}
	if inst.HasSelection() {
		t.Fatal("expected selection to be cleared")
	}
}
