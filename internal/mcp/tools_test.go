package mcp

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/aptitek/netyapi/internal/cdp"
	"github.com/aptitek/netyapi/internal/netypareo"
)

type fakeTransport struct{}

func (fakeTransport) Fetch(_ context.Context, req cdp.Request) (cdp.Response, error) {
	if strings.Contains(req.Path, "/cahier-de-textes/ajouter/") {
		return cdp.Response{Status: 200, Body: `{"code_net_cahier":500001}`}, nil
	}
	return cdp.Response{Status: 200, Body: `<script>var groupesFI = [{"codeGroupe":200001,"nomGroupe":"MIA4"}];</script>`}, nil
}

func TestRegisterNetYpareoToolsAndDispatch(t *testing.T) {
	srv := NewServer("netyapi", "0.2.0")
	RegisterNetYpareoTools(srv, netypareo.NewClient(fakeTransport{}))

	if len(srv.Definitions()) != 8 {
		t.Fatalf("expected 8 MCP tools, got %d", len(srv.Definitions()))
	}
	resp := srv.handleToolCall(
		context.Background(),
		1,
		json.RawMessage(`{"name":"netypareo_save_cahier_texte","arguments":{"session_id":300001,"title":"T","content":"C"}}`),
	)
	if resp.Error != nil {
		t.Fatalf("unexpected RPC error: %+v", resp.Error)
	}
	raw, err := json.Marshal(resp.Result)
	if err != nil || !strings.Contains(string(raw), "500001") {
		t.Fatalf("expected 500001 in result, got %s (err=%v)", string(raw), err)
	}
}
