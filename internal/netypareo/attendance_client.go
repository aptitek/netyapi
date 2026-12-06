package netypareo

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/aptitek/netyapi/internal/cdp"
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

// LoadAppreciations fetches the subject appreciation JSON table for a group, period, and subject.
func LoadAppreciations(
	ctx context.Context,
	client *Client,
	input domain.AppreciationSaveInput,
) (string, []domain.AppreciationRow, error) {
	sessionID := resolveAppreciationSession(ctx, client, input)
	form := url.Values{
		"codeRessource":         {strconv.Itoa(input.GroupID)},
		"typeRessource":         {strconv.Itoa(domain.TypeGroupe)},
		"codePeriodeEvaluation": {strconv.Itoa(input.PeriodID)},
		"codeMatiere":           {strconv.Itoa(input.SubjectID)},
		"codeSession":           {strconv.Itoa(sessionID)},
	}
	resp, err := postFormAJAX(ctx, client, "/index.php/evaluation/appreciations-matiere/tableau/", form)
	if err != nil {
		return "", nil, err
	}
	return ParseAppreciationTable(resp.Body)
}

// SaveAppreciations submits subject appreciations via POST /evaluation/appreciations-matiere/save/.
func SaveAppreciations(ctx context.Context, client *Client, input domain.AppreciationSaveInput) error {
	sessionID := resolveAppreciationSession(ctx, client, input)
	form := url.Values{
		"codePeriodeEvaluation": {strconv.Itoa(input.PeriodID)},
		"codeMatiere":           {strconv.Itoa(input.SubjectID)},
		"codeSession":           {strconv.Itoa(sessionID)},
	}
	for field, text := range input.Entries {
		form.Set(normalizeAppreciationField(field), text)
	}
	resp, err := postFormAJAX(ctx, client, "/index.php/evaluation/appreciations-matiere/save/", form)
	if err != nil {
		return err
	}
	return ParseAppreciationSaveResponse(resp.Body)
}

func resolveAppreciationSession(ctx context.Context, client *Client, input domain.AppreciationSaveInput) int {
	if input.SessionID != 0 {
		return input.SessionID
	}
	periods, err := client.ListPeriods(ctx, input.GroupID)
	if err != nil {
		return -1
	}
	for _, p := range periods {
		if p.Code == input.PeriodID && p.SessionID != 0 {
			return p.SessionID
		}
	}
	return -1
}

func normalizeAppreciationField(field string) string {
	trimmed := strings.TrimSpace(field)
	if strings.HasPrefix(trimmed, "appreciation[") {
		return trimmed
	}
	if _, err := strconv.Atoi(trimmed); err == nil {
		return fmt.Sprintf("appreciation[%s]", trimmed)
	}
	return trimmed
}

func postFormAJAX(ctx context.Context, client *Client, path string, form url.Values) (cdp.Response, error) {
	resp, err := client.transport.Fetch(ctx, cdp.Request{
		Method:      http.MethodPost,
		Path:        path,
		Body:        form.Encode(),
		ContentType: formContentTypeUTF8,
		AJAX:        true,
	})
	if err != nil {
		return cdp.Response{}, err
	}
	if resp.Status >= 400 {
		return cdp.Response{}, fmt.Errorf("POST %s: HTTP %d", path, resp.Status)
	}
	return resp, nil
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
	_, err := postFormAJAX(ctx, client, path, form)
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
