package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/aptitek/netyapi/internal/domain"
	"github.com/aptitek/netyapi/internal/netypareo"
)

func runAppreciations(args []string) error {
	fs := flag.NewFlagSet("appreciations", flag.ContinueOnError)
	cdpURL := fs.String("cdp", envOrDefault("NETYAPI_CDP_URL", defaultCDPURL), "URL Chrome CDP")
	groupID := fs.Int("group", 0, "codeGroupe")
	periodID := fs.Int("period", 0, "codePeriodeEvaluation")
	subjectID := fs.Int("subject", 0, "codeMatiere")
	setPair := fs.String("set", "", "Champ=Texte pour enregistrer")
	asJSON := fs.Bool("json", false, "Sortie JSON structuree")
	if err := fs.Parse(args); err != nil {
		return err
	}
	return runWithClient(*cdpURL, 20*time.Second, func(ctx context.Context, client *netypareo.Client) error {
		input := domain.AppreciationSaveInput{GroupID: *groupID, PeriodID: *periodID, SubjectID: *subjectID}
		csrf, rows, err := netypareo.LoadAppreciations(ctx, client, input)
		if err != nil {
			return err
		}
		if *setPair != "" {
			input.CSRFToken = csrf
			field, err := saveSingleAppreciation(ctx, client, input, *setPair)
			if err != nil {
				return err
			}
			return emitResult(*asJSON, map[string]any{"saved": 1, "field": field}, fmt.Sprintf("Appreciation enregistree (%s)", field))
		}
		if *asJSON {
			return writeJSON(os.Stdout, map[string]any{"rows": rows})
		}
		for _, r := range rows {
			fmt.Printf("#%d  %s  [%s] = %s\n", r.StudentID, r.StudentName, r.FieldName, r.Appreciation)
		}
		return nil
	})
}

func saveSingleAppreciation(
	ctx context.Context,
	client *netypareo.Client,
	input domain.AppreciationSaveInput,
	pair string,
) (string, error) {
	key, val, ok := strings.Cut(pair, "=")
	field := strings.TrimSpace(key)
	if !ok || field == "" {
		return "", fmt.Errorf("format --set invalide %q (attendu champ=texte)", pair)
	}
	input.Entries = map[string]string{field: strings.TrimSpace(val)}
	return field, netypareo.SaveAppreciations(ctx, client, input)
}

func runAppel(args []string) error {
	fs := flag.NewFlagSet("appel", flag.ContinueOnError)
	cdpURL := fs.String("cdp", envOrDefault("NETYAPI_CDP_URL", defaultCDPURL), "URL Chrome CDP")
	seance := fs.Int("seance", 0, "codeSeance")
	absentsRaw := fs.String("absent", "", "Liste CSV des codeApprenant absents")
	motif := fs.String("motif", "60", "Code motif absence (defaut: 60)")
	submit := fs.Bool("submit", false, "Valider l'appel sur NetYPareo")
	asJSON := fs.Bool("json", false, "Sortie JSON structuree")
	if err := fs.Parse(args); err != nil {
		return err
	}
	return runWithClient(*cdpURL, 20*time.Second, func(ctx context.Context, client *netypareo.Client) error {
		csrf, students, err := netypareo.LoadAppel(ctx, client, *seance)
		if err != nil {
			return err
		}
		if *submit {
			count, err := submitAppelAction(ctx, client, domain.AppelInput{
				SessionID: *seance, CSRFToken: csrf, MotifCode: *motif,
			}, *absentsRaw)
			if err != nil {
				return err
			}
			return emitResult(*asJSON, map[string]any{"session_id": *seance, "absents": count, "ok": true},
				fmt.Sprintf("Appel valide pour seance #%d (%d absents)", *seance, count))
		}
		return printAppelStudents(*seance, students, *asJSON)
	})
}

func submitAppelAction(ctx context.Context, client *netypareo.Client, input domain.AppelInput, absentsRaw string) (int, error) {
	absentIDs, err := parseIDList(absentsRaw)
	if err != nil {
		return 0, err
	}
	teacherID, err := client.TeacherID(ctx)
	if err != nil {
		return 0, err
	}
	input.TeacherID = teacherID
	input.AbsentIDs = absentIDs
	return len(absentIDs), netypareo.SubmitAppel(ctx, client, input)
}

func printAppelStudents(seance int, students []domain.AttendanceStudent, asJSON bool) error {
	if asJSON {
		return writeJSON(os.Stdout, map[string]any{"session_id": seance, "students": students})
	}
	for _, st := range students {
		fmt.Printf("#%d  %s  absent=%v\n", st.StudentID, st.StudentName, st.Absent)
	}
	return nil
}

func runEmargement(args []string) error {
	fs := flag.NewFlagSet("emargement", flag.ContinueOnError)
	cdpURL := fs.String("cdp", envOrDefault("NETYAPI_CDP_URL", defaultCDPURL), "URL Chrome CDP")
	seance := fs.Int("seance", 0, "codeSeance")
	action := fs.String("action", "", "absent|remove-absent|retard|remove-retard|sign|cancel")
	student := fs.Int("student", 0, "codeApprenant")
	minutes := fs.Int("minutes", 0, "Duree retard/depart en minutes")
	motif := fs.String("motif", "", "Code motif")
	asJSON := fs.Bool("json", false, "Sortie JSON structuree")
	if err := fs.Parse(args); err != nil {
		return err
	}
	return runWithClient(*cdpURL, 20*time.Second, func(ctx context.Context, client *netypareo.Client) error {
		act := domain.EmargementAction{
			SessionID: *seance, StudentID: *student, Action: *action, DurationMin: *minutes, MotifCode: *motif,
		}
		if err := netypareo.RunEmargement(ctx, client, act); err != nil {
			return err
		}
		return emitResult(*asJSON, map[string]any{"session_id": *seance, "action": *action, "ok": true},
			fmt.Sprintf("Emargement '%s' execute pour seance #%d", *action, *seance))
	})
}

func runICS(args []string) error {
	fs := flag.NewFlagSet("ics", flag.ContinueOnError)
	cdpURL := fs.String("cdp", envOrDefault("NETYAPI_CDP_URL", defaultCDPURL), "URL Chrome CDP")
	from := fs.String("from", "01-09-2026", "Date debut JJ-MM-AAAA")
	to := fs.String("to", "30-06-2027", "Date fin JJ-MM-AAAA")
	maxDays := fs.Int("max-days", 30, "Nombre max de jours")
	calName := fs.String("name", "NetYPareo Planning", "Nom du calendrier ICS")
	outPath := fs.String("out", "", "Fichier .ics de sortie (defaut: stdout)")
	asJSON := fs.Bool("json", false, "Sortie JSON structuree")
	if err := fs.Parse(args); err != nil {
		return err
	}
	return runWithClient(*cdpURL, 30*time.Second, func(ctx context.Context, client *netypareo.Client) error {
		ics, count, err := netypareo.ExportPlanningICS(ctx, client, netypareo.ICSExportQuery{
			FromDash: *from, ToDash: *to, MaxDays: *maxDays, CalName: *calName,
		})
		if err != nil {
			return err
		}
		if *outPath != "" {
			if err := os.WriteFile(*outPath, []byte(ics), 0o600); err != nil {
				return err
			}
			return emitResult(*asJSON, map[string]any{"events": count, "out": *outPath},
				fmt.Sprintf("Calendrier ICS ecrit dans %s (%d seances)", *outPath, count))
		}
		if *asJSON {
			return writeJSON(os.Stdout, map[string]any{"events": count, "ics": ics})
		}
		fmt.Print(ics)
		return nil
	})
}

func parseIDList(raw string) ([]int, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	parts := strings.Split(raw, ",")
	ids := make([]int, 0, len(parts))
	for _, p := range parts {
		id, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil || id <= 0 {
			return nil, fmt.Errorf("identifiant apprenant invalide: %q", p)
		}
		ids = append(ids, id)
	}
	return ids, nil
}
