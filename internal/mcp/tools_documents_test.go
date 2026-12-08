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
	case strings.Contains(req.Path, "/personnel/accueil"):
		return cdp.Response{Status: 200, Body: `var codeRessource = 689986;`}, nil
	case strings.Contains(req.Path, "/planning/seance/cahier-de-textes/"):
		return cdp.Response{Status: 200, Body: `<div class="js-net-cahier"><div class="category-header-title">Cours Docker</div><a href="/index.php/pedagogie/cahier-de-textes/saisir/300001/500001/">Modifier</a></div>`}, nil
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
		`{"name":"netypareo_get_cahier","arguments":{"session_id":300001}}`,
	)
	if err != nil || count != 19 || !strings.Contains(out, "500001") || !strings.Contains(out, "Cours Docker") {
		t.Fatalf("expected cahier 500001 with 19 tools, got count=%d out=%s err=%v", count, out, err)
	}
	count, out, err = invokeMCPTool(
		docsFakeTransport{},
		`{"name":"netypareo_list_cahier_documents","arguments":{"session_id":300001}}`,
	)
	if err != nil || count != 19 || !strings.Contains(out, "cours.pdf") || !strings.Contains(out, "500001") {
		t.Fatalf("expected auto-resolved cours.pdf with 19 tools, got count=%d out=%s err=%v", count, out, err)
	}
}
