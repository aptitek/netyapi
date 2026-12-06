package main

import (
	"testing"
)

func TestRunSchemaAndHelpSucceed(t *testing.T) {
	if err := run([]string{"--help"}); err != nil {
		t.Fatalf("expected --help to succeed, got %v", err)
	}
	if err := run([]string{"schema"}); err != nil {
		t.Fatalf("expected schema to succeed, got %v", err)
	}
	if err := run([]string{"unknown-subcmd"}); err == nil {
		t.Fatal("expected error for unknown subcommand")
	}
}
