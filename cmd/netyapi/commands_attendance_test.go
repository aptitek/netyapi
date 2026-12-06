package main

import "testing"

func TestParseIDList(t *testing.T) {
	ids, err := parseIDList("600001, 600002")
	if err != nil || len(ids) != 2 || ids[0] != 600001 || ids[1] != 600002 {
		t.Fatalf("unexpected parsed IDs: %v (err=%v)", ids, err)
	}
	if _, err := parseIDList("abc"); err == nil {
		t.Fatal("expected error for non-numeric ID")
	}
}
