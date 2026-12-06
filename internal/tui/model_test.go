package tui

import (
	"testing"

	"github.com/aptitek/netyapi/internal/domain"
	tea "github.com/charmbracelet/bubbletea"
)

func TestModelTabNavigationAndSelection(t *testing.T) {
	m := NewModel(nil)
	updated, cmd := m.Update(loadedDataMsg{
		teacherID: 100001,
		sessions: []domain.Session{
			{Code: 100, DateFR: "04/01/2027", Title: "Docker"},
			{Code: 101, DateFR: "05/01/2027", Title: "K8s"},
		},
		groups: []domain.Group{
			{Code: 200001, Name: "[BDX] MIA4 28.1"},
		},
	})
	if cmd != nil {
		t.Fatal("expected nil cmd on loadedDataMsg")
	}
	cur := updated.(Model)
	if len(cur.sessions) != 2 || cur.teacherID != 100001 {
		t.Fatalf("expected loaded sessions and teacherID, got %+v", cur)
	}

	next, cmd := cur.Update(tea.KeyMsg{Type: tea.KeyDown})
	if cmd != nil {
		t.Fatal("expected nil cmd on KeyDown")
	}
	cur = next.(Model)
	if cur.sessionIdx != 1 {
		t.Fatalf("expected sessionIdx=1 after Down, got %d", cur.sessionIdx)
	}

	next, cmd = cur.Update(tea.KeyMsg{Type: tea.KeyTab})
	if cmd != nil {
		t.Fatal("expected nil cmd on KeyTab")
	}
	cur = next.(Model)
	if cur.activeTab != tabDevoir {
		t.Fatalf("expected activeTab=%d after Tab, got %d", tabDevoir, cur.activeTab)
	}
}
