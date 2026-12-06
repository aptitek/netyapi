package mcp

import (
	"context"
	"os"

	"github.com/aptitek/netyapi/internal/domain"
	"github.com/aptitek/netyapi/internal/netypareo"
)

func registerAttendanceTools(srv *Server, client *netypareo.Client) {
	srv.Register(defGetAppreciations(), handleGetAppreciations(client))
	srv.Register(defSaveAppreciations(), handleSaveAppreciations(client))
	srv.Register(defGetAppel(), handleGetAppel(client))
	srv.Register(defSubmitAppel(), handleSubmitAppel(client))
	srv.Register(defEmargement(), handleEmargement(client))
	srv.Register(defExportICS(), handleExportICS(client))
}

func defGetAppreciations() ToolDefinition {
	return ToolDefinition{
		Name:        "netypareo_get_appreciations",
		Description: "Load student subject appreciations for a group, evaluation period, and subject.",
		InputSchema: objSchema(map[string]any{
			"group_id":   intProp("NetYPareo codeGroupe"),
			"period_id":  intProp("NetYPareo codePeriodeEvaluation"),
			"subject_id": intProp("NetYPareo codeMatiere"),
		}, []string{"group_id", "period_id", "subject_id"}),
	}
}

func defSaveAppreciations() ToolDefinition {
	return ToolDefinition{
		Name:        "netypareo_save_appreciations",
		Description: "Save subject appreciations (map of textarea field_name to appreciation text).",
		InputSchema: objSchema(map[string]any{
			"group_id":   intProp("NetYPareo codeGroupe"),
			"period_id":  intProp("NetYPareo codePeriodeEvaluation"),
			"subject_id": intProp("NetYPareo codeMatiere"),
			"entries":    map[string]any{"type": "object", "description": "Map of field_name -> appreciation text"},
		}, []string{"group_id", "period_id", "subject_id", "entries"}),
	}
}

func defGetAppel() ToolDefinition {
	return ToolDefinition{
		Name:        "netypareo_get_appel",
		Description: "Load the attendance roll-call student list for a session_id.",
		InputSchema: objSchema(map[string]any{
			"session_id": intProp("NetYPareo codeSeance"),
		}, []string{"session_id"}),
	}
}

func defSubmitAppel() ToolDefinition {
	return ToolDefinition{
		Name:        "netypareo_submit_appel",
		Description: "Validate an attendance roll call (appel) marking absent student_ids.",
		InputSchema: objSchema(map[string]any{
			"session_id": intProp("NetYPareo codeSeance"),
			"absent_ids": map[string]any{"type": "array", "items": map[string]any{"type": "integer"}, "description": "List of absent student IDs"},
			"motif_code": strProp("Optional absence motif code (default: 60)"),
		}, []string{"session_id"}),
	}
}

func defEmargement() ToolDefinition {
	return ToolDefinition{
		Name:        "netypareo_emargement",
		Description: "Execute an emargement action (absent, remove-absent, retard, remove-retard, sign, cancel) for a session.",
		InputSchema: objSchema(map[string]any{
			"session_id":   intProp("NetYPareo codeSeance"),
			"action":       strProp("Action: absent, remove-absent, retard, remove-retard, sign, cancel"),
			"student_id":   intProp("Student ID (required for absent/retard actions)"),
			"duration_min": intProp("Duration in minutes for retard/depart"),
			"motif_code":   strProp("Optional motif code"),
		}, []string{"session_id", "action"}),
	}
}

func defExportICS() ToolDefinition {
	return ToolDefinition{
		Name:        "netypareo_export_planning_ics",
		Description: "Export the teacher's NetYPareo planning over a date range (DD-MM-YYYY) to RFC 5545 iCalendar (.ics).",
		InputSchema: objSchema(map[string]any{
			"from":     strProp("Start date DD-MM-YYYY (default: 01-09-2026)"),
			"to":       strProp("End date DD-MM-YYYY (default: 30-06-2027)"),
			"max_days": intProp("Maximum number of session days to fetch (default: 30)"),
			"cal_name": strProp("Calendar title (default: NetYPareo Planning)"),
			"out_path": strProp("Optional local file path to write the .ics file"),
		}, nil),
	}
}

type appreciationParams struct {
	GroupID   int               `json:"group_id"`
	PeriodID  int               `json:"period_id"`
	SubjectID int               `json:"subject_id"`
	Entries   map[string]string `json:"entries"`
}

func handleGetAppreciations(client *netypareo.Client) ToolHandler {
	return jsonToolHandler(func(ctx context.Context, p appreciationParams) (any, error) {
		_, rows, err := netypareo.LoadAppreciations(ctx, client, domain.AppreciationSaveInput{
			GroupID: p.GroupID, PeriodID: p.PeriodID, SubjectID: p.SubjectID,
		})
		return map[string]any{"rows": rows}, err
	})
}

func handleSaveAppreciations(client *netypareo.Client) ToolHandler {
	return jsonToolHandler(func(ctx context.Context, p appreciationParams) (any, error) {
		in := domain.AppreciationSaveInput{
			GroupID: p.GroupID, PeriodID: p.PeriodID, SubjectID: p.SubjectID, Entries: p.Entries,
		}
		csrf, _, err := netypareo.LoadAppreciations(ctx, client, in)
		if err != nil {
			return nil, err
		}
		in.CSRFToken = csrf
		return map[string]any{"saved": len(p.Entries)}, netypareo.SaveAppreciations(ctx, client, in)
	})
}

func handleGetAppel(client *netypareo.Client) ToolHandler {
	type params struct {
		SessionID int `json:"session_id"`
	}
	return jsonToolHandler(func(ctx context.Context, p params) (any, error) {
		_, students, err := netypareo.LoadAppel(ctx, client, p.SessionID)
		return map[string]any{"session_id": p.SessionID, "students": students}, err
	})
}

type submitAppelParams struct {
	SessionID int    `json:"session_id"`
	AbsentIDs []int  `json:"absent_ids"`
	MotifCode string `json:"motif_code"`
}

func handleSubmitAppel(client *netypareo.Client) ToolHandler {
	return jsonToolHandler(func(ctx context.Context, p submitAppelParams) (any, error) {
		teacherID, err := client.TeacherID(ctx)
		if err != nil {
			return nil, err
		}
		csrf, _, err := netypareo.LoadAppel(ctx, client, p.SessionID)
		if err != nil {
			return nil, err
		}
		err = netypareo.SubmitAppel(ctx, client, domain.AppelInput{
			SessionID: p.SessionID, TeacherID: teacherID, CSRFToken: csrf, AbsentIDs: p.AbsentIDs, MotifCode: p.MotifCode,
		})
		return map[string]any{"session_id": p.SessionID, "absents": len(p.AbsentIDs)}, err
	})
}

func handleEmargement(client *netypareo.Client) ToolHandler {
	type params struct {
		SessionID   int    `json:"session_id"`
		StudentID   int    `json:"student_id"`
		Action      string `json:"action"`
		DurationMin int    `json:"duration_min"`
		MotifCode   string `json:"motif_code"`
	}
	return jsonToolHandler(func(ctx context.Context, p params) (any, error) {
		err := netypareo.RunEmargement(ctx, client, domain.EmargementAction{
			SessionID: p.SessionID, StudentID: p.StudentID, Action: p.Action, DurationMin: p.DurationMin, MotifCode: p.MotifCode,
		})
		if err != nil {
			return nil, err
		}
		return map[string]any{"session_id": p.SessionID, "action": p.Action, "ok": true}, nil
	})
}

func handleExportICS(client *netypareo.Client) ToolHandler {
	type params struct {
		From    string `json:"from"`
		To      string `json:"to"`
		MaxDays int    `json:"max_days"`
		CalName string `json:"cal_name"`
		OutPath string `json:"out_path"`
	}
	return jsonToolHandler(func(ctx context.Context, p params) (any, error) {
		from, to, maxDays := normalizeSessionQuery(p.From, p.To, p.MaxDays)
		if p.MaxDays <= 0 {
			maxDays = 30
		}
		ics, count, err := netypareo.ExportPlanningICS(ctx, client, netypareo.ICSExportQuery{
			FromDash: from, ToDash: to, MaxDays: maxDays, CalName: p.CalName,
		})
		if err != nil {
			return nil, err
		}
		if p.OutPath != "" {
			if err := os.WriteFile(p.OutPath, []byte(ics), 0o600); err != nil {
				return nil, err
			}
		}
		return map[string]any{"events": count, "out_path": p.OutPath, "ics": ics}, nil
	})
}
