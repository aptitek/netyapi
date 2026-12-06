package tui

import (
	"errors"
	"strings"
	"testing"

	"github.com/aptitek/netyapi/internal/domain"
)

func TestFormatImportResults(t *testing.T) {
	out := formatImportResults([]domain.BatchResult{
		{ClassRef: "MIA4", DevoirRef: "400001", DevoirID: 400001, Matched: 12},
		{ClassRef: "MIA5", DevoirRef: "TP2", Err: errors.New("classe introuvable")},
	})
	if !strings.Contains(out, "OK   MIA4 / 400001 (#400001) : 12 notes") {
		t.Fatalf("missing OK line in %q", out)
	}
	if !strings.Contains(out, "ERR  MIA5 / TP2 : classe introuvable") {
		t.Fatalf("missing ERR line in %q", out)
	}
}
