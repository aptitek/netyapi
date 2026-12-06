package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/aptitek/netyapi/internal/csvimport"
	"github.com/aptitek/netyapi/internal/domain"
	"github.com/aptitek/netyapi/internal/netypareo"
)

// RegisterNetYpareoTools registers all NetYParéo teacher tools on the MCP server.
func RegisterNetYpareoTools(srv *Server, client *netypareo.Client) {
	srv.Register(defListSessions(), handleListSessions(client))
	srv.Register(defSaveCahier(), handleSaveCahier(client))
	srv.Register(defListGroups(), handleListGroups(client))
	srv.Register(defListPeriodsSubjects(), handleListPeriodsSubjects(client))
	srv.Register(defListDevoirs(), handleListDevoirs(client))
	srv.Register(defCreateDevoir(), handleCreateDevoir(client))
	srv.Register(defGetDevoirNotes(), handleGetDevoirNotes(client))
	srv.Register(defImportCSV(), handleImportCSV(client))
}

func handleListSessions(client *netypareo.Client) ToolHandler {
	return func(ctx context.Context, raw json.RawMessage) (any, error) {
		var p struct {
			From  string `json:"from"`
			To    string `json:"to"`
			Limit int    `json:"limit"`
		}
		if err := decodeArgs(raw, &p); err != nil {
			return nil, err
		}
		from, to, limit := normalizeSessionQuery(p.From, p.To, p.Limit)
		teacherID, err := client.TeacherID(ctx)
		if err != nil {
			return nil, err
		}
		days, err := client.ListSessionDays(ctx, teacherID, from, to)
		if err != nil {
			return nil, err
		}
		sessions := collectSessions(ctx, client, days, limit)
		return map[string]any{"teacher_id": teacherID, "days": days, "sessions": sessions}, nil
	}
}

func normalizeSessionQuery(from, to string, limit int) (string, string, int) {
	if from == "" {
		from = "01-09-2026"
	}
	if to == "" {
		to = "30-06-2027"
	}
	if limit <= 0 {
		limit = 5
	}
	return from, to, limit
}

func collectSessions(ctx context.Context, client *netypareo.Client, days []string, limit int) []domain.Session {
	var sessions []domain.Session
	for i, d := range days {
		if i >= limit {
			break
		}
		items, err := client.ListDaySessions(ctx, d)
		if err == nil {
			sessions = append(sessions, items...)
		}
	}
	return sessions
}

func handleSaveCahier(client *netypareo.Client) ToolHandler {
	return func(ctx context.Context, raw json.RawMessage) (any, error) {
		var p struct {
			SessionID int    `json:"session_id"`
			CahierID  int    `json:"cahier_id"`
			Title     string `json:"title"`
			Content   string `json:"content"`
		}
		if err := decodeArgs(raw, &p); err != nil {
			return nil, err
		}
		id, err := client.SaveCahierTexte(ctx, domain.CahierTexteInput{
			CahierID:  p.CahierID,
			SessionID: p.SessionID,
			Title:     p.Title,
			Content:   p.Content,
		})
		if err != nil {
			return nil, err
		}
		return map[string]int{"code_net_cahier": id}, nil
	}
}

func handleListGroups(client *netypareo.Client) ToolHandler {
	return func(ctx context.Context, _ json.RawMessage) (any, error) {
		_, groups, evalTypes, err := client.LoadDevoirFormData(ctx)
		if err != nil {
			return nil, err
		}
		return map[string]any{"groups": groups, "eval_types": evalTypes}, nil
	}
}

func handleListPeriodsSubjects(client *netypareo.Client) ToolHandler {
	return func(ctx context.Context, raw json.RawMessage) (any, error) {
		var p struct {
			GroupID int `json:"group_id"`
		}
		if err := decodeArgs(raw, &p); err != nil {
			return nil, err
		}
		periods, err := client.ListPeriods(ctx, p.GroupID)
		if err != nil {
			return nil, err
		}
		var subjects []domain.Subject
		if len(periods) > 0 {
			subjects, err = client.ListSubjects(ctx, p.GroupID, periods[0].Code)
			if err != nil {
				return nil, err
			}
		}
		return map[string]any{"periods": periods, "subjects": subjects}, nil
	}
}

func handleListDevoirs(client *netypareo.Client) ToolHandler {
	return func(ctx context.Context, _ json.RawMessage) (any, error) {
		devoirs, err := client.ListDevoirs(ctx)
		if err != nil {
			return nil, err
		}
		return map[string]any{"devoirs": devoirs}, nil
	}
}

func handleCreateDevoir(client *netypareo.Client) ToolHandler {
	return func(ctx context.Context, raw json.RawMessage) (any, error) {
		var p struct {
			GroupID     int    `json:"group_id"`
			PeriodID    int    `json:"period_id"`
			SubjectID   int    `json:"subject_id"`
			EvalTypeID  int    `json:"eval_type_id"`
			Coefficient string `json:"coefficient"`
			Date        string `json:"date"`
			Theme       string `json:"theme"`
		}
		if err := decodeArgs(raw, &p); err != nil {
			return nil, err
		}
		id, err := client.CreateDevoir(ctx, domain.DevoirInput{
			GroupID:     p.GroupID,
			PeriodID:    p.PeriodID,
			SubjectID:   p.SubjectID,
			EvalTypeID:  p.EvalTypeID,
			Coefficient: p.Coefficient,
			DateFR:      p.Date,
			Theme:       p.Theme,
		})
		if err != nil {
			return nil, err
		}
		return map[string]int{"code_devoir": id}, nil
	}
}

func handleGetDevoirNotes(client *netypareo.Client) ToolHandler {
	return func(ctx context.Context, raw json.RawMessage) (any, error) {
		var p struct {
			DevoirID int `json:"devoir_id"`
		}
		if err := decodeArgs(raw, &p); err != nil {
			return nil, err
		}
		_, rows, err := client.LoadDevoirNotes(ctx, p.DevoirID)
		if err != nil {
			return nil, err
		}
		return map[string]any{"devoir_id": p.DevoirID, "students": rows}, nil
	}
}

func handleImportCSV(client *netypareo.Client) ToolHandler {
	return func(ctx context.Context, raw json.RawMessage) (any, error) {
		var p struct {
			CSVPath       string `json:"csv_path"`
			CSVContent    string `json:"csv_content"`
			DryRun        *bool  `json:"dry_run"`
			CreateMissing bool   `json:"create_missing"`
		}
		if err := decodeArgs(raw, &p); err != nil {
			return nil, err
		}
		data, err := readCSVPayload(p.CSVPath, p.CSVContent)
		if err != nil {
			return nil, err
		}
		batches, err := csvimport.ParseCSV(data, time.Now().Format("02/01/2006"))
		if err != nil {
			return nil, err
		}
		dryRun := p.DryRun == nil || *p.DryRun
		results, err := netypareo.ImportBatches(ctx, client, batches, netypareo.ImportOptions{
			DryRun:        dryRun,
			CreateMissing: p.CreateMissing,
		})
		if err != nil {
			return nil, err
		}
		return map[string]any{"dry_run": dryRun, "results": results}, nil
	}
}

func readCSVPayload(path, inline string) ([]byte, error) {
	if inline != "" {
		return []byte(inline), nil
	}
	if path == "" {
		return nil, fmt.Errorf("csv_path ou csv_content requis")
	}
	return os.ReadFile(path)
}

func decodeArgs(raw json.RawMessage, dst any) error {
	if len(raw) == 0 {
		return nil
	}
	return json.Unmarshal(raw, dst)
}
