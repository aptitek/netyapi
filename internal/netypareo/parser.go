package netypareo

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/aptitek/netyapi/internal/domain"
	"golang.org/x/net/html"
)

var (
	reCodeRessource  = regexp.MustCompile(`codeRessource\s*=\s*(\d+)`)
	reGroupesFI      = regexp.MustCompile(`var\s+groupesFI\s*=\s*(\[[\s\S]*?\]);`)
	reDevoirEditURL  = regexp.MustCompile(`/evaluation/devoir/(?:notes/)?editer/(\d+)/`)
	reNoteNameID     = regexp.MustCompile(`valeurNotes\[(\d+)\]`)
	reAbsenceNameID  = regexp.MustCompile(`codeMotifAbsences\[(\d+)\]`)
	reCahierIDFromJS = regexp.MustCompile(`"code_net_cahier"\s*:\s*(\d+)`)
)

// ParseTeacherID extracts the logged-in teacher's codeRessource from /personnel/accueil.
func ParseTeacherID(pageHTML string) (int, error) {
	m := reCodeRessource.FindStringSubmatch(pageHTML)
	if len(m) < 2 {
		return 0, fmt.Errorf("codeRessource formateur introuvable dans la page d'accueil")
	}
	return strconv.Atoi(m[1])
}

// ParsePlanningDays parses the JSON returned by /planning/datepicker/infos/...
func ParsePlanningDays(rawJSON string) ([]string, error) {
	var payload struct {
		Jours []string `json:"jours"`
	}
	if err := json.Unmarshal([]byte(rawJSON), &payload); err != nil {
		return nil, fmt.Errorf("decodage jours planning: %w", err)
	}
	return payload.Jours, nil
}

type rawSeance struct {
	Code        int      `json:"code"`
	Libelle     string   `json:"libelle"`
	MinuteDebut int      `json:"minuteDebut"`
	Duree       int      `json:"duree"`
	Detail      []string `json:"detail"`
	Icones      []struct {
		Libelle string `json:"libelle"`
	} `json:"icones"`
	Metadatas struct {
		CodeMatiere  int   `json:"codeMatiere"`
		CodesGroupes []int `json:"codesGroupes"`
	} `json:"metadatas"`
}

// ParsePlanningDaySessions parses /planning/jour/ajax/{JJ}/{MM}/{AAAA} into domain.Session list.
func ParsePlanningDaySessions(rawJSON, dateFR string) ([]domain.Session, error) {
	var payload struct {
		Semaines []struct {
			Ressources []struct {
				Seances []rawSeance `json:"seances"`
			} `json:"ressources"`
		} `json:"semaines"`
	}
	if err := json.Unmarshal([]byte(rawJSON), &payload); err != nil {
		return nil, fmt.Errorf("decodage seances du %s: %w", dateFR, err)
	}
	var sessions []domain.Session
	for _, sem := range payload.Semaines {
		for _, res := range sem.Ressources {
			sessions = append(sessions, convertRawSeances(res.Seances, dateFR)...)
		}
	}
	return sessions, nil
}

func convertRawSeances(raw []rawSeance, dateFR string) []domain.Session {
	sessions := make([]domain.Session, 0, len(raw))
	for _, s := range raw {
		sessions = append(sessions, domain.Session{
			Code:        s.Code,
			DateFR:      dateFR,
			Title:       s.Libelle,
			StartMinute: s.MinuteDebut,
			DurationMin: s.Duree,
			GroupNames:  strings.Join(s.Detail, " | "),
			SubjectID:   s.Metadatas.CodeMatiere,
			GroupIDs:    s.Metadatas.CodesGroupes,
			HasCahier:   hasCahierIcon(s),
		})
	}
	return sessions
}

func hasCahierIcon(s rawSeance) bool {
	for _, ic := range s.Icones {
		if strings.Contains(strings.ToLower(ic.Libelle), "cahier") {
			return true
		}
	}
	return false
}

// ParseCahierResponse extracts code_net_cahier from POST /pedagogie/cahier-de-textes/ajouter/.
func ParseCahierResponse(raw string) (int, error) {
	var payload struct {
		CodeNetCahier int `json:"code_net_cahier"`
	}
	if err := json.Unmarshal([]byte(raw), &payload); err == nil && payload.CodeNetCahier > 0 {
		return payload.CodeNetCahier, nil
	}
	if m := reCahierIDFromJS.FindStringSubmatch(raw); len(m) >= 2 {
		return strconv.Atoi(m[1])
	}
	return 0, fmt.Errorf("reponse cahier de textes inattendue: %.120s", raw)
}

// ParseDevoirEditPage extracts antiCSRFToken, groups (groupesFI), and evaluation types.
func ParseDevoirEditPage(pageHTML string) (string, []domain.Group, []domain.EvalType, error) {
	doc, err := html.Parse(strings.NewReader(pageHTML))
	if err != nil {
		return "", nil, nil, err
	}
	csrf := findInputValue(doc, "antiCSRFToken")
	evalTypes := parseSelectOptions(doc, "codeTypeEvaluation")

	var groups []domain.Group
	if m := reGroupesFI.FindStringSubmatch(pageHTML); len(m) >= 2 {
		if err := json.Unmarshal([]byte(m[1]), &groups); err != nil {
			return "", nil, nil, fmt.Errorf("decodage groupesFI: %w", err)
		}
	}
	return csrf, groups, evalTypes, nil
}

type rawPeriod struct {
	Code       int    `json:"codePeriodeEvaluation"`
	Name       string `json:"nomPeriodeEvaluation"`
	StartDate  string `json:"dateDeb"`
	EndDate    string `json:"dateFin"`
	Periodicite *struct {
		CodeSession int `json:"codeSession"`
	} `json:"periodiciteEvaluation"`
}

func (r rawPeriod) toDomain() domain.EvalPeriod {
	sid := 0
	if r.Periodicite != nil {
		sid = r.Periodicite.CodeSession
	}
	return domain.EvalPeriod{
		Code:      r.Code,
		Name:      r.Name,
		StartDate: r.StartDate,
		EndDate:   r.EndDate,
		SessionID: sid,
	}
}

// ParsePeriods parses /evaluation/devoir/periode-ressource/lister/... keeping only valid open periods.
func ParsePeriods(rawJSON string) ([]domain.EvalPeriod, error) {
	var payload struct {
		Available []rawPeriod `json:"PERIODES_DISPONIBLES"`
		Locked    []rawPeriod `json:"PERIODES_VERROUILLEES"`
		Invalid   []rawPeriod `json:"PERIODES_INVALIDES"`
	}
	if err := json.Unmarshal([]byte(rawJSON), &payload); err != nil {
		return nil, fmt.Errorf("decodage periodes: %w", err)
	}
	blocked := make(map[int]bool, len(payload.Locked)+len(payload.Invalid))
	for _, p := range payload.Locked {
		blocked[p.Code] = true
	}
	for _, p := range payload.Invalid {
		blocked[p.Code] = true
	}
	var valid []domain.EvalPeriod
	for _, p := range payload.Available {
		if !blocked[p.Code] {
			valid = append(valid, p.toDomain())
		}
	}
	if len(valid) == 0 {
		out := make([]domain.EvalPeriod, 0, len(payload.Available))
		for _, p := range payload.Available {
			out = append(out, p.toDomain())
		}
		return out, nil
	}
	return valid, nil
}

// ParseSubjects parses /evaluation/devoir/matiere-avec-referentiel/lister/...
func ParseSubjects(rawJSON string) ([]domain.Subject, error) {
	var subjects []domain.Subject
	if err := json.Unmarshal([]byte(rawJSON), &subjects); err != nil {
		return nil, fmt.Errorf("decodage matieres: %w", err)
	}
	return subjects, nil
}

// ParseDevoirList extracts existing devoir IDs from /evaluation/devoir/lister/.
func ParseDevoirList(pageHTML string) []domain.Devoir {
	seen := make(map[int]bool)
	var devoirs []domain.Devoir
	for _, m := range reDevoirEditURL.FindAllStringSubmatch(pageHTML, -1) {
		id, err := strconv.Atoi(m[1])
		if err != nil || seen[id] {
			continue
		}
		seen[id] = true
		devoirs = append(devoirs, domain.Devoir{Code: id, Theme: fmt.Sprintf("Devoir #%d", id)})
	}
	return devoirs
}

// ParseCreatedDevoirID extracts the created codeDevoir from the redirected URL.
func ParseCreatedDevoirID(finalURL string) (int, error) {
	m := reDevoirEditURL.FindStringSubmatch(finalURL)
	if len(m) < 2 {
		return 0, fmt.Errorf("creation devoir non confirmee (redirection vers %s)", finalURL)
	}
	return strconv.Atoi(m[1])
}

// ParseNotesForm extracts antiCSRFToken and every student's note slot.
func ParseNotesForm(pageHTML string) (string, []domain.StudentGrade, error) {
	return parsePolymorphRows(pageHTML, parseStudentRow)
}
