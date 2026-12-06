package tui

import (
	"strings"
	"testing"
)

func TestDefaultPaletteRendersText(t *testing.T) {
	p := DefaultPalette()
	rendered := p.Header.Render("NetYapi")
	if !strings.Contains(rendered, "NetYapi") {
		t.Fatalf("expected rendered header to contain NetYapi, got %q", rendered)
	}
	card := p.Card.Render("Contenu")
	if !strings.Contains(card, "Contenu") {
		t.Fatalf("expected rendered card to contain Contenu, got %q", card)
	}
}
