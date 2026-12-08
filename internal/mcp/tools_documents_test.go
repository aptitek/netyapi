package mcp

import (
	"context"
	"strings"
	"testing"

	"github.com/aptitek/netyapi/internal/cdp"
)

type docsFakeTransport struct{}

func (docsFakeTransport) Fetch(_ context.Context, req cdp.Request) (cdp.Response, error) {
	switch {
	case strings.Contains(req.Path, "/cahier-de-textes/saisir/"):
		return cdp.Response{Status: 200, Body: `var currentFsParams = 'fs123';`}, nil
	case strings.Contains(req.Path, "/document/liste/1/"):
		return cdp.Response{Status: 200, Body: `var fsParams = 'fs456'; var directoryPath = "88330"; <table><tr><td></td><td><a href="/index.php/document/telecharger/?file=tok1" title="cours.pdf">cours.pdf</a></td><td>PDF</td><td>-</td><td>Prof</td><td>08/12/2026</td></tr></table>`}, nil
	default:
		return cdp.Response{Status: 200, Body: `{}`}, nil
	}
}

func TestDocumentMCPTools(t *testing.T) {
	count, out, err := invokeMCPTool(
		docsFakeTransport{},
		`{"name":"netypareo_list_cahier_documents","arguments":{"session_id":300001,"cahier_id":500001}}`,
	)
	if err != nil || count != 18 || !strings.Contains(out, "cours.pdf") {
		t.Fatalf("expected cours.pdf with 18 tools, got count=%d out=%s err=%v", count, out, err)
	}
}
