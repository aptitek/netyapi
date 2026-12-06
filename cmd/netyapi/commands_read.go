package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/aptitek/netyapi/internal/domain"
	"github.com/aptitek/netyapi/internal/netypareo"
)

type sessionQuery struct {
	from  string
	to    string
	limit int
}

func runReadCommand(
	name string,
	args []string,
	fn func(ctx context.Context, client *netypareo.Client) (any, []string, error),
) error {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	cdpURL := fs.String("cdp", envOrDefault("NETYAPI_CDP_URL", defaultCDPURL), "URL Chrome CDP")
	asJSON := fs.Bool("json", false, "Sortie JSON structuree")
	if err := fs.Parse(args); err != nil {
		return err
	}
	client, cleanup, err := connectClient(*cdpURL)
	if err != nil {
		return err
	}
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	payload, lines, err := fn(ctx, client)
	if err != nil {
		return err
	}
	if *asJSON {
		return writeJSON(os.Stdout, payload)
	}
	for _, line := range lines {
		fmt.Println(line)
	}
	return nil
}

func runSessions(args []string) error {
	fs := flag.NewFlagSet("sessions", flag.ContinueOnError)
	cdpURL := fs.String("cdp", envOrDefault("NETYAPI_CDP_URL", defaultCDPURL), "URL Chrome CDP")
	from := fs.String("from", "01-09-2026", "Date debut JJ-MM-AAAA")
	to := fs.String("to", "30-06-2027", "Date fin JJ-MM-AAAA")
	limit := fs.Int("limit", 5, "Nombre max de jours a charger")
	asJSON := fs.Bool("json", false, "Sortie JSON structuree")
	if err := fs.Parse(args); err != nil {
		return err
	}
	client, cleanup, err := connectClient(*cdpURL)
	if err != nil {
		return err
	}
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	teacherID, days, sessions, err := loadTeacherSessions(ctx, client, sessionQuery{from: *from, to: *to, limit: *limit})
	if err != nil {
		return err
	}
	if *asJSON {
		return writeJSON(os.Stdout, map[string]any{"teacher_id": teacherID, "days": days, "sessions": sessions})
	}
	for _, s := range sessions {
		fmt.Printf("#%d  %s  %s  %s (%s)\n", s.Code, s.DateFR, domain.FormatTimeRange(s.StartMinute, s.DurationMin), s.Title, s.GroupNames)
	}
	return nil
}

func loadTeacherSessions(
	ctx context.Context,
	client *netypareo.Client,
	q sessionQuery,
) (int, []string, []domain.Session, error) {
	teacherID, err := client.TeacherID(ctx)
	if err != nil {
		return 0, nil, nil, err
	}
	days, err := client.ListSessionDays(ctx, teacherID, q.from, q.to)
	if err != nil {
		return 0, nil, nil, err
	}
	var sessions []domain.Session
	for i, d := range days {
		if i >= q.limit {
			break
		}
		if items, err := client.ListDaySessions(ctx, d); err == nil {
			sessions = append(sessions, items...)
		}
	}
	return teacherID, days, sessions, nil
}

func runGroups(args []string) error {
	return runReadCommand("groups", args, func(ctx context.Context, client *netypareo.Client) (any, []string, error) {
		_, groups, evalTypes, err := client.LoadDevoirFormData(ctx)
		if err != nil {
			return nil, nil, err
		}
		lines := make([]string, 0, len(groups))
		for _, g := range groups {
			lines = append(lines, fmt.Sprintf("#%d  %s (%d apprenants)", g.Code, g.Name, g.StudentNum))
		}
		return map[string]any{"groups": groups, "eval_types": evalTypes}, lines, nil
	})
}

func runDevoirs(args []string) error {
	return runReadCommand("devoirs", args, func(ctx context.Context, client *netypareo.Client) (any, []string, error) {
		devoirs, err := client.ListDevoirs(ctx)
		if err != nil {
			return nil, nil, err
		}
		lines := make([]string, 0, len(devoirs))
		for _, d := range devoirs {
			lines = append(lines, fmt.Sprintf("#%d  %s", d.Code, d.Theme))
		}
		return map[string]any{"devoirs": devoirs}, lines, nil
	})
}
