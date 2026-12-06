package mcp

import "testing"

func TestSchemasHaveObjectType(t *testing.T) {
	defs := []ToolDefinition{
		defListSessions(),
		defSaveCahier(),
		defListGroups(),
		defListPeriodsSubjects(),
		defListDevoirs(),
		defCreateDevoir(),
		defGetDevoirNotes(),
		defImportCSV(),
	}
	for _, d := range defs {
		if d.Name == "" || d.Description == "" {
			t.Fatalf("empty name or description in %+v", d)
		}
		if d.InputSchema["type"] != "object" {
			t.Fatalf("expected object schema for %s", d.Name)
		}
	}
}
