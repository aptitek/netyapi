package cdp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSelectTargetMatchesHost(t *testing.T) {
	targets := []targetInfo{
		{Type: "browser_ui", URL: "chrome://omnibox", WebSocketDebuggerURL: "ws://a"},
		{Type: "page", URL: "https://example.com", WebSocketDebuggerURL: "ws://b"},
		{Type: "page", URL: "https://ecole-ipssi.ymag.cloud/index.php/personnel/accueil", WebSocketDebuggerURL: "ws://c"},
	}

	ws, tab, err := selectTarget(targets, "ymag.cloud")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ws != "ws://c" || !strings.Contains(tab, "ymag.cloud") {
		t.Fatalf("unexpected target: ws=%s tab=%s", ws, tab)
	}
}

func TestConnectReturnsErrorWhenNoMatch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := w.Write([]byte(`[{"type":"page","url":"https://other.local","webSocketDebuggerUrl":"ws://x"}]`)); err != nil {
			t.Errorf("write failed: %v", err)
		}
	}))
	defer srv.Close()

	if _, err := Connect(context.Background(), srv.URL, "ymag.cloud"); err == nil {
		t.Fatal("expected error when no matching tab exists")
	}
}

func TestBuildFetchExpressionAndChromeLookup(t *testing.T) {
	expr := buildFetchExpression(`{"method":"GET","path":"/index.php/rester-connecter/"}`)
	if !strings.Contains(expr, "/index.php/rester-connecter/") {
		t.Fatalf("expected expression to contain path, got %s", expr)
	}
	if !strings.Contains(expr, "windows-1252") {
		t.Fatal("expected expression to handle windows-1252 decoding")
	}
	bin, err := FindChromeBinary()
	if err == nil && bin == "" {
		t.Fatal("FindChromeBinary returned empty path without error")
	}
}
