package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestServerInitializeListAndCall(t *testing.T) {
	srv := NewServer("netyapi", "0.2.0")
	srv.Register(ToolDefinition{
		Name:        "echo",
		Description: "Echo input",
		InputSchema: map[string]any{"type": "object"},
	}, func(_ context.Context, args json.RawMessage) (any, error) {
		return map[string]string{"raw": string(args)}, nil
	})

	input := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"echo","arguments":{"hi":"world"}}}`,
	}, "\n") + "\n"

	var out bytes.Buffer
	if err := srv.Serve(context.Background(), strings.NewReader(input), &out); err != nil {
		t.Fatalf("Serve failed: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 responses, got %d:\n%s", len(lines), out.String())
	}
	if !strings.Contains(lines[0], `"protocolVersion"`) {
		t.Fatalf("missing protocolVersion in %s", lines[0])
	}
	if !strings.Contains(lines[1], `"echo"`) {
		t.Fatalf("missing tool name in %s", lines[1])
	}
	if !strings.Contains(lines[2], `world`) {
		t.Fatalf("missing echo payload in %s", lines[2])
	}
}
