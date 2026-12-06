package netypareo

import (
	"strings"
	"testing"

	"golang.org/x/net/html"
)

func TestHTMLHelpersExtractInputAndOptions(t *testing.T) {
	raw := `<form><input name="antiCSRFToken" value="abc"/><select name="codeTypeEvaluation"><option value="">-</option><option value="4">DM</option></select></form>`
	doc, err := html.Parse(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if got := findInputValue(doc, "antiCSRFToken"); got != "abc" {
		t.Fatalf("expected abc, got %q", got)
	}
	opts := parseSelectOptions(doc, "codeTypeEvaluation")
	if len(opts) != 1 || opts[0].Code != 4 || opts[0].Name != "DM" {
		t.Fatalf("unexpected options: %+v", opts)
	}
}
