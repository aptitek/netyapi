package mcp

func defListSessions() ToolDefinition {
	return ToolDefinition{
		Name:        "netypareo_list_sessions",
		Description: "List teacher sessions (seances) over a date range (DD-MM-YYYY) with session IDs and cahier status.",
		InputSchema: objSchema(map[string]any{
			"from":  strProp("Start date DD-MM-YYYY (default: 01-09-2026)"),
			"to":    strProp("End date DD-MM-YYYY (default: 30-06-2027)"),
			"limit": intProp("Max number of days to fetch (default: 5)"),
		}, nil),
	}
}

func defSaveCahier() ToolDefinition {
	return ToolDefinition{
		Name:        "netypareo_save_cahier_texte",
		Description: "Create or update a cahier de textes entry for a given NetYPareo session_id.",
		InputSchema: objSchema(map[string]any{
			"session_id": intProp("NetYPareo codeSeance"),
			"title":      strProp("Title of the cahier de textes entry"),
			"content":    strProp("Text or simple HTML content"),
			"cahier_id":  intProp("Optional existing code_net_cahier to update"),
		}, []string{"session_id", "title", "content"}),
	}
}

func defListGroups() ToolDefinition {
	return ToolDefinition{
		Name:        "netypareo_list_groups",
		Description: "List teacher classes/groups and available evaluation types.",
		InputSchema: objSchema(map[string]any{}, nil),
	}
}

func defListPeriodsSubjects() ToolDefinition {
	return ToolDefinition{
		Name:        "netypareo_list_periods_subjects",
		Description: "List open evaluation periods and subjects (matieres) for a group_id.",
		InputSchema: objSchema(map[string]any{
			"group_id": intProp("NetYPareo codeGroupe"),
		}, []string{"group_id"}),
	}
}

func defListDevoirs() ToolDefinition {
	return ToolDefinition{
		Name:        "netypareo_list_devoirs",
		Description: "List existing devoirs visible to the logged-in teacher.",
		InputSchema: objSchema(map[string]any{}, nil),
	}
}

func defCreateDevoir() ToolDefinition {
	return ToolDefinition{
		Name:        "netypareo_create_devoir",
		Description: "Create a new devoir (assignment/exam) for a group, period, and subject.",
		InputSchema: objSchema(map[string]any{
			"group_id":     intProp("NetYPareo codeGroupe"),
			"period_id":    intProp("NetYPareo codePeriodeEvaluation"),
			"subject_id":   intProp("NetYPareo codeMatiere"),
			"theme":        strProp("Devoir title/theme"),
			"date":         strProp("Date in JJ/MM/AAAA format"),
			"coefficient":  strProp("Optional numeric coefficient (default: 1)"),
			"eval_type_id": intProp("Optional codeTypeEvaluation (default: 4)"),
		}, []string{"group_id", "period_id", "subject_id", "theme", "date"}),
	}
}

func defGetDevoirNotes() ToolDefinition {
	return ToolDefinition{
		Name:        "netypareo_get_devoir_notes",
		Description: "Read all student rows and existing grades for a devoir_id.",
		InputSchema: objSchema(map[string]any{
			"devoir_id": intProp("NetYPareo codeDevoir"),
		}, []string{"devoir_id"}),
	}
}

func defImportCSV() ToolDefinition {
	return ToolDefinition{
		Name:        "netypareo_import_csv_grades",
		Description: "Import multi-class and multi-devoir grades from a CSV file path or inline csv_content.",
		InputSchema: objSchema(map[string]any{
			"csv_path":       strProp("Path to local CSV file"),
			"csv_content":    strProp("Inline CSV content (alternative to csv_path)"),
			"dry_run":        boolProp("Preview matching without writing to NetYPareo (default: true)"),
			"create_missing": boolProp("Automatically create missing devoirs (default: false)"),
		}, nil),
	}
}

func objSchema(props map[string]any, required []string) map[string]any {
	schema := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func strProp(desc string) map[string]any  { return map[string]any{"type": "string", "description": desc} }
func intProp(desc string) map[string]any  { return map[string]any{"type": "integer", "description": desc} }
func boolProp(desc string) map[string]any { return map[string]any{"type": "boolean", "description": desc} }
