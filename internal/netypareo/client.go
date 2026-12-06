package netypareo

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/aptitek/netyapi/internal/cdp"
	"github.com/aptitek/netyapi/internal/domain"
)

const formContentType = "application/x-www-form-urlencoded; charset=UTF-8"

// Transport abstracts authenticated HTTP execution (implemented by cdp.Client).
type Transport interface {
	Fetch(ctx context.Context, req cdp.Request) (cdp.Response, error)
}

// Client provides high-level NetYParéo teacher operations.
type Client struct {
	transport Transport
}

// NewClient wraps a Transport into a NetYParéo teacher API client.
func NewClient(transport Transport) *Client {
	return &Client{transport: transport}
}

// TeacherID fetches /personnel/accueil and extracts the logged-in teacher's codeRessource.
func (c *Client) TeacherID(ctx context.Context) (int, error) {
	resp, err := c.get(ctx, "/index.php/personnel/accueil", false)
	if err != nil {
		return 0, err
	}
	return ParseTeacherID(resp.Body)
}

// ListSessionDays returns dates (JJ/MM/AAAA) having sessions in [fromDDMMYYYY, toDDMMYYYY].
func (c *Client) ListSessionDays(ctx context.Context, teacherID int, fromDash, toDash string) ([]string, error) {
	path := fmt.Sprintf("/index.php/planning/datepicker/infos/%d/%d/%s/%s/1/1",
		domain.TypePersonnel, teacherID, fromDash, toDash)
	resp, err := c.get(ctx, path, true)
	if err != nil {
		return nil, err
	}
	return ParsePlanningDays(resp.Body)
}

// ListDaySessions returns all sessions for dateFR (JJ/MM/AAAA).
func (c *Client) ListDaySessions(ctx context.Context, dateFR string) ([]domain.Session, error) {
	parts := strings.Split(strings.TrimSpace(dateFR), "/")
	if len(parts) != 3 {
		return nil, fmt.Errorf("date invalide %q (attendu JJ/MM/AAAA)", dateFR)
	}
	path := fmt.Sprintf("/index.php/planning/jour/ajax/%s/%s/%s", parts[0], parts[1], parts[2])
	resp, err := c.get(ctx, path, true)
	if err != nil {
		return nil, err
	}
	return ParsePlanningDaySessions(resp.Body, dateFR)
}

// SaveCahierTexte creates or updates a cahier de textes for a session and returns code_net_cahier.
func (c *Client) SaveCahierTexte(ctx context.Context, input domain.CahierTexteInput) (int, error) {
	if input.SessionID <= 0 {
		return 0, fmt.Errorf("codeSeance requis")
	}
	cahierID := "null"
	if input.CahierID > 0 {
		cahierID = strconv.Itoa(input.CahierID)
	}
	form := url.Values{
		"code_net_cahier":  {cahierID},
		"code_seance":      {strconv.Itoa(input.SessionID)},
		"is_cahier_groupe": {"1"},
		"nom_net_cahier":   {input.Title},
		"memo_net_cahier":  {input.Content},
	}
	resp, err := c.postForm(ctx, "/index.php/pedagogie/cahier-de-textes/ajouter/", form)
	if err != nil {
		return 0, err
	}
	return ParseCahierResponse(resp.Body)
}

// LoadDevoirFormData loads antiCSRFToken, groups, and evaluation types from /evaluation/devoir/editer/.
func (c *Client) LoadDevoirFormData(ctx context.Context) (string, []domain.Group, []domain.EvalType, error) {
	resp, err := c.get(ctx, "/index.php/evaluation/devoir/editer/", false)
	if err != nil {
		return "", nil, nil, err
	}
	return ParseDevoirEditPage(resp.Body)
}

// ListPeriods returns open evaluation periods for a group.
func (c *Client) ListPeriods(ctx context.Context, groupID int) ([]domain.EvalPeriod, error) {
	path := fmt.Sprintf("/index.php/evaluation/devoir/periode-ressource/lister/%d/%d", domain.TypeGroupe, groupID)
	resp, err := c.get(ctx, path, true)
	if err != nil {
		return nil, err
	}
	return ParsePeriods(resp.Body)
}

// ListSubjects returns subjects available for a group and evaluation period.
func (c *Client) ListSubjects(ctx context.Context, groupID, periodID int) ([]domain.Subject, error) {
	path := fmt.Sprintf("/index.php/evaluation/devoir/matiere-avec-referentiel/lister/%d/%d/%d",
		domain.TypeGroupe, groupID, periodID)
	resp, err := c.get(ctx, path, true)
	if err != nil {
		return nil, err
	}
	return ParseSubjects(resp.Body)
}

// CreateDevoir creates an assignment and returns the created codeDevoir.
func (c *Client) CreateDevoir(ctx context.Context, input domain.DevoirInput) (int, error) {
	csrf, _, _, err := c.LoadDevoirFormData(ctx)
	if err != nil {
		return 0, err
	}
	if csrf == "" {
		return 0, fmt.Errorf("antiCSRFToken introuvable sur /evaluation/devoir/editer/")
	}
	pubDate := input.PublishDateFR
	if pubDate == "" {
		pubDate = input.DateFR
	}
	coeff := input.Coefficient
	if coeff == "" {
		coeff = "1"
	}
	evalType := input.EvalTypeID
	if evalType == 0 {
		evalType = 4
	}
	form := url.Values{
		"antiCSRFToken":         {csrf},
		"codeRessource":         {strconv.Itoa(input.GroupID)},
		"typeRessource":         {strconv.Itoa(domain.TypeGroupe)},
		"codeDevoir":            {""},
		"codeTypeEvaluation":    {strconv.Itoa(evalType)},
		"coefficient":           {coeff},
		"codeGroupe":            {strconv.Itoa(input.GroupID)},
		"codeFormation":         {""},
		"codePeriodeEvaluation": {strconv.Itoa(input.PeriodID)},
		"codeMatiere":           {strconv.Itoa(input.SubjectID)},
		"dateDevoir":            {input.DateFR},
		"datePublication":       {pubDate},
		"themeDevoir":           {input.Theme},
		"redirectTo":            {"@editerNotesDevoir"},
	}
	resp, err := c.postForm(ctx, "/index.php/evaluation/devoir/modifier/", form)
	if err != nil {
		return 0, err
	}
	return ParseCreatedDevoirID(resp.FinalURL)
}

// ListDevoirs returns existing devoirs visible to the teacher.
func (c *Client) ListDevoirs(ctx context.Context) ([]domain.Devoir, error) {
	resp, err := c.get(ctx, "/index.php/evaluation/devoir/lister/", false)
	if err != nil {
		return nil, err
	}
	return ParseDevoirList(resp.Body), nil
}

// LoadDevoirNotes fetches /evaluation/devoir/notes/editer/{devoirID}/ and parses student slots.
func (c *Client) LoadDevoirNotes(ctx context.Context, devoirID int) (string, []domain.StudentGrade, error) {
	path := fmt.Sprintf("/index.php/evaluation/devoir/notes/editer/%d/", devoirID)
	resp, err := c.get(ctx, path, false)
	if err != nil {
		fallback := fmt.Sprintf("/index.php/evaluation/devoir/prepare-notes/%d/%%40editerNotesDevoir/", devoirID)
		resp, err = c.get(ctx, fallback, false)
		if err != nil {
			return "", nil, err
		}
	}
	return ParseNotesForm(resp.Body)
}

// SaveDevoirNotes submits all student grades/absences in one POST request.
func (c *Client) SaveDevoirNotes(
	ctx context.Context,
	devoirID int,
	csrf string,
	updates []domain.GradeUpdate,
) error {
	form := url.Values{
		"antiCSRFToken": {csrf},
		"codeDevoir":    {strconv.Itoa(devoirID)},
		"redirectTo":    {""},
	}
	for _, u := range updates {
		form.Set(fmt.Sprintf("valeurNotes[%d]", u.NoteID), u.Value)
		form.Set(fmt.Sprintf("codeMotifAbsences[%d]", u.NoteID), u.AbsenceCode)
	}
	resp, err := c.postForm(ctx, "/index.php/evaluation/devoir/notes/modifier/", form)
	if err != nil {
		return err
	}
	if resp.Status >= 400 {
		return fmt.Errorf("echec sauvegarde notes (HTTP %d)", resp.Status)
	}
	return nil
}

func (c *Client) get(ctx context.Context, path string, ajax bool) (cdp.Response, error) {
	resp, err := c.transport.Fetch(ctx, cdp.Request{Method: http.MethodGet, Path: path, AJAX: ajax})
	if err != nil {
		return cdp.Response{}, err
	}
	if resp.Status >= 400 {
		return cdp.Response{}, fmt.Errorf("GET %s: HTTP %d", path, resp.Status)
	}
	return resp, nil
}

func (c *Client) postForm(ctx context.Context, path string, form url.Values) (cdp.Response, error) {
	resp, err := c.transport.Fetch(ctx, cdp.Request{
		Method:      http.MethodPost,
		Path:        path,
		Body:        form.Encode(),
		ContentType: formContentType,
	})
	if err != nil {
		return cdp.Response{}, err
	}
	if resp.Status >= 400 {
		return cdp.Response{}, fmt.Errorf("POST %s: HTTP %d", path, resp.Status)
	}
	return resp, nil
}
