package tui

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/aptitek/netyapi/internal/csvimport"
	"github.com/aptitek/netyapi/internal/domain"
	"github.com/aptitek/netyapi/internal/netypareo"
	tea "github.com/charmbracelet/bubbletea"
)

func loadInitialDataCmd(client *netypareo.Client) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()

		teacherID, err := client.TeacherID(ctx)
		if err != nil {
			return loadedDataMsg{err: err}
		}
		_, groups, _, err := client.LoadDevoirFormData(ctx)
		if err != nil {
			return loadedDataMsg{err: err}
		}
		devoirs, err := client.ListDevoirs(ctx)
		if err != nil {
			devoirs = nil
		}
		days, err := client.ListSessionDays(ctx, teacherID, "01-09-2026", "30-06-2027")
		if err != nil {
			days = nil
		}
		var sessions []domain.Session
		for i, day := range days {
			if i >= 5 {
				break
			}
			daySessions, err := client.ListDaySessions(ctx, day)
			if err == nil {
				sessions = append(sessions, daySessions...)
			}
		}
		return loadedDataMsg{
			teacherID: teacherID,
			sessions:  sessions,
			groups:    groups,
			devoirs:   devoirs,
		}
	}
}

func saveCahierCmd(client *netypareo.Client, input domain.CahierTexteInput) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		id, err := client.SaveCahierTexte(ctx, input)
		if err != nil {
			return actionDoneMsg{err: err}
		}
		return actionDoneMsg{status: fmt.Sprintf("Cahier de textes enregistre (#%d)", id)}
	}
}

func createDevoirCmd(client *netypareo.Client, groupID int, theme, dateFR string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		periods, err := client.ListPeriods(ctx, groupID)
		if err != nil || len(periods) == 0 {
			return actionDoneMsg{err: fmt.Errorf("aucune periode ouverte pour le groupe %d", groupID)}
		}
		subjects, err := client.ListSubjects(ctx, groupID, periods[0].Code)
		if err != nil || len(subjects) == 0 {
			return actionDoneMsg{err: fmt.Errorf("aucune matiere pour le groupe %d", groupID)}
		}
		id, err := client.CreateDevoir(ctx, domain.DevoirInput{
			GroupID:   groupID,
			PeriodID:  periods[0].Code,
			SubjectID: subjects[0].Code,
			DateFR:    dateFR,
			Theme:     theme,
		})
		if err != nil {
			return actionDoneMsg{err: err}
		}
		return actionDoneMsg{status: fmt.Sprintf("Devoir cree avec succes (#%d)", id)}
	}
}

func importCSVCmd(client *netypareo.Client, path string, dryRun bool) tea.Cmd {
	return func() tea.Msg {
		raw, err := os.ReadFile(path)
		if err != nil {
			return actionDoneMsg{err: err}
		}
		batches, err := csvimport.ParseCSV(raw, time.Now().Format("02/01/2006"))
		if err != nil {
			return actionDoneMsg{err: err}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		results, err := netypareo.ImportBatches(ctx, client, batches, netypareo.ImportOptions{
			DryRun:        dryRun,
			CreateMissing: true,
		})
		if err != nil {
			return actionDoneMsg{err: err}
		}
		return actionDoneMsg{status: formatImportResults(results)}
	}
}

func formatImportResults(results []domain.BatchResult) string {
	lines := make([]string, 0, len(results))
	for _, r := range results {
		if r.Err != nil {
			lines = append(lines, fmt.Sprintf("ERR  %s / %s : %v", r.ClassRef, r.DevoirRef, r.Err))
			continue
		}
		lines = append(lines, fmt.Sprintf("OK   %s / %s (#%d) : %d notes", r.ClassRef, r.DevoirRef, r.DevoirID, r.Matched))
	}
	return strings.Join(lines, "\n")
}
