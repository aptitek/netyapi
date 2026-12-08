package main

import "testing"

func TestSplitCSVStrings(t *testing.T) {
	got := splitCSVStrings(" 42, 43 , , 44 ")
	if len(got) != 3 || got[0] != "42" || got[1] != "43" || got[2] != "44" {
		t.Fatalf("unexpected split result: %v", got)
	}
}
