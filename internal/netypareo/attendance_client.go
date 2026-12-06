package netypareo

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/aptitek/netyapi/internal/domain"
	"github.com/aptitek/netyapi/internal/ical"
)

// ICSExportQuery holds parameters for exporting a teacher's schedule to ICS.
type ICSExportQuery struct {
	FromDash string
	ToDash   string
	MaxDays  int
	CalName  string
}

// LoadAppreciations fetches the subject appreciation table for a group, period, and subject.
func LoadAppreciations(
	ctx context.Context,
	client *Client,
	input domain.AppreciationSaveInput,
) (string, []domain.AppreciationRow, error) {
	form := url.Values{
		"codeRessource":         {strconv.Itoa(input.GroupID)},
		"typeRessource":         {strconv.Itoa(domain.TypeGroupe)},
		"codePeriodeEvaluation": {strconv.Itoa(input.PeriodID)},
		"codeMatiere":           {strconv.Itoa(input.SubjectID)},
	}
	resp, err := client.postForm(ctx, "/index.php/evaluation/appreciations-matiere/tableau/", form)
	if err != nil {
		return "", nil, err
	}
	return ParseAppreciationTable(resp.Body)
}

// SaveAppreciations submits subject appreciations via POST /evaluation/appreciations-matiere/save/.
func SaveAppreciations(ctx context.Context, client *Client, input domain.AppreciationSaveInput) error {
	form := url.Values{
		"codeRessource":         {strconv.Itoa(input.GroupID)},
		"typeRessource":         {strconv.Itoa(domain.TypeGroupe)},
		"codePeriodeEvaluation": {strconv.Itoa(input.PeriodID)},
		"codeMatiere":           {strconv.Itoa(input.SubjectID)},
	}
	if input.CSRFToken != "" {
		form.Set("antiCSRFToken", input.CSRFToken)
	}
	for field, text := range input.Entries {
		form.Set(field, text)
	}
	_, err := client.postForm(ctx, "/index.php/evaluation/appreciations-matiere/save/", form)
	return err
}

// LoadAppel fetches the attendance roll-call page for a session.
func LoadAppel(ctx context.Context, client *Client, sessionID int) (string, []domain.AttendanceStudent, error) {
	path := fmt.Sprintf("/index.php/appel/saisir/planning/%d/", sessionID)
	resp, err := client.get(ctx, path, false)
	if err != nil {
		return "", nil, err
	}
	return ParseAppelPage(resp.Body)
}

// SubmitAppel validates a roll call via POST /appel/valider/planning/.
func SubmitAppel(ctx context.Context, client *Client, input domain.AppelInput) error {
	if input.SessionID <= 0 {
		return fmt.Errorf("codeSeance requis")
	}
	form := url.Values{
		"antiCSRFToken": {input.CSRFToken},
		"codeRessource": {strconv.Itoa(input.TeacherID)},
		"typeRessource": {strconv.Itoa(domain.TypePersonnel)},
		"codeSeance":    {strconv.Itoa(input.SessionID)},
	}
	motif := input.MotifCode
	if motif == "" {
		motif = "60"
	}
	for _, studentID := range input.AbsentIDs {
		form.Add("absents[]", strconv.Itoa(studentID))
		form.Set(fmt.Sprintf("codeMotif[%d]", studentID), motif)
	}
	_, err := client.postForm(ctx, "/index.php/appel/valider/planning/", form)
	return err
}

// RunEmargement executes one dematerialized emargement action on NetYParéo.
func RunEmargement(ctx context.Context, client *Client, action domain.EmargementAction) error {
	if err := domain.ValidateEmargementAction(action); err != nil {
		return err
	}
	path, form := buildEmargementRequest(action)
	_, err := client.postForm(ctx, path, form)
	return err
}

func buildEmargementRequest(action domain.EmargementAction) (string, url.Values) {
	form := url.Values{"codeSeance": {strconv.Itoa(action.SessionID)}}
	if action.StudentID > 0 {
		form.Set("codeApprenant", strconv.Itoa(action.StudentID))
	}
	if action.MotifCode != "" {
		form.Set("codeMotif", action.MotifCode)
	}
	if action.DurationMin > 0 {
		form.Set("duree", strconv.Itoa(action.DurationMin))
	}
	routes := map[string]string{
		"absent":        "/index.php/emargement/absence/",
		"remove-absent": "/index.php/emargement/supprimer-absence/",
		"retard":        "/index.php/emargement/retard-depart/",
		"remove-retard": "/index.php/emargement/supprimer-retard/",
		"sign":          "/index.php/emargement/enregistrer-emargement/",
		"cancel":        "/index.php/emargement/annuler/",
	}
	return routes[action.Action], form
}

// ExportPlanningICS fetches teacher sessions over a date range and generates an RFC 5545 .ics string.
func ExportPlanningICS(ctx context.Context, client *Client, q ICSExportQuery) (string, int, error) {
	teacherID, err := client.TeacherID(ctx)
	if err != nil {
		return "", 0, err
	}
	days, err := client.ListSessionDays(ctx, teacherID, q.FromDash, q.ToDash)
	if err != nil {
		return "", 0, err
	}
	var sessions []domain.Session
	for i, d := range days {
		if q.MaxDays > 0 && i >= q.MaxDays {
			break
		}
		if items, err := client.ListDaySessions(ctx, d); err == nil {
			sessions = append(sessions, items...)
		}
	}
	content, err := ical.GenerateICS(q.CalName, sessions, time.Now())
	if err != nil {
		return "", 0, err
	}
	return content, len(sessions), nil
}
