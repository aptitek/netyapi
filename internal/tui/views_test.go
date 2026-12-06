package tui

import (
	"strings"
	"testing"

	"github.com/aptitek/netyapi/internal/domain"
)

func TestRenderViewContainsAllTabsAndData(t *testing.T) {
	m := NewModel(nil)
	m.sessions = []domain.Session{{Code: 300001, DateFR: "04/01/2027", Title: "DOCKER", StartMinute: 540, DurationMin: 240}}
	out := m.View()
	if !strings.Contains(out, "Cahier de textes") || !strings.Contains(out, "DOCKER") {
		t.Fatalf("expected view to contain tab title and session, got:\n%s", out)
	}

	m.activeTab = tabCSV
	csvOut := m.View()
	if !strings.Contains(csvOut, "Import CSV multi-classes") {
		t.Fatalf("expected CSV tab content, got:\n%s", csvOut)
	}
}
