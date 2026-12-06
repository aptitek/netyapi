package mcp

import (
	"context"
	"encoding/json"
	"fmt"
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

func invokeMCPTool(tr netypareo.Transport, callJSON string) (int, string, error) {
	srv := NewServer("netyapi", "0.3.0")
	RegisterNetYpareoTools(srv, netypareo.NewClient(tr))
	resp := srv.handleToolCall(context.Background(), 1, json.RawMessage(callJSON))
	if resp.Error != nil {
		return len(srv.Definitions()), "", fmt.Errorf("rpc error %d: %s", resp.Error.Code, resp.Error.Message)
	}
	raw, err := json.Marshal(resp.Result)
	return len(srv.Definitions()), string(raw), err
}

func TestRegisterNetYpareoToolsAndDispatch(t *testing.T) {
	count, out, err := invokeMCPTool(
		fakeTransport{},
		`{"name":"netypareo_save_cahier_texte","arguments":{"session_id":300001,"title":"T","content":"C"}}`,
	)
	if err != nil || count != 14 || !strings.Contains(out, "500001") {
		t.Fatalf("unexpected tool dispatch: count=%d out=%s err=%v", count, out, err)
	}
}
