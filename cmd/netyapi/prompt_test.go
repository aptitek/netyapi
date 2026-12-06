package main

import (
	"strings"
	"testing"
)

func TestBuildInstallPromptVariants(t *testing.T) {
	agy := buildInstallPrompt("antigravity")
	if !strings.Contains(agy, "agy plugin install") || !strings.Contains(agy, appVersion) {
		t.Fatalf("expected antigravity install instructions and version, got:\n%s", agy)
	}
	generic := buildInstallPrompt("cursor")
	if !strings.Contains(generic, `["mcp"]`) {
		t.Fatalf("expected MCP server snippet for generic target, got:\n%s", generic)
	}
	if err := run([]string{"prompt", "--target", "antigravity"}); err != nil {
		t.Fatalf("expected run prompt to succeed, got %v", err)
	}
}
