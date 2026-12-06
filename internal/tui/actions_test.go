package tui

import (
	"strings"
	"testing"
)

func TestTriggerPrimaryActionRequiresClient(t *testing.T) {
	m := NewModel(nil)
	updated, cmd := triggerPrimaryAction(m, false)
	if cmd != nil {
		t.Fatal("expected nil cmd when client is missing")
	}
	cur := updated.(Model)
	if !strings.Contains(cur.errText, "non connecte") {
		t.Fatalf("expected error message, got %q", cur.errText)
	}
}
