package domain

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

const (
	TypePersonnel = 93500
	TypeGroupe    = 63000
	TypeFormation = 56500
	TypeApprenant = 7500
)

// Session represents a scheduled teaching session in NetYParéo.
type Session struct {
	Code        int
	DateFR      string
	Title       string
	StartMinute int
	DurationMin int
	GroupNames  string
	SubjectID   int
	GroupIDs    []int
	HasCahier   bool
}

// CahierTexteInput holds fields required to create or update a cahier de textes.
type CahierTexteInput struct {
	CahierID  int
	SessionID int
	Title     string
	Content   string
}

// Group represents a NetYParéo student class/group.
type Group struct {
	Code        int    `json:"codeGroupe"`
	Name        string `json:"nomGroupe"`
	ShortName   string `json:"abregeGroupe"`
	FormationID int    `json:"codeFormation"`
	StudentNum  int    `json:"nbApprenant"`
}

// EvalPeriod represents an evaluation period for a group.
type EvalPeriod struct {
	Code      int    `json:"codePeriodeEvaluation"`
	Name      string `json:"nomPeriodeEvaluation"`
	StartDate string `json:"dateDeb"`
	EndDate   string `json:"dateFin"`
	SessionID int    `json:"codeSession,omitempty"`
}

// Subject represents a subject/matière linked to a group and period.
type Subject struct {
	Code int    `json:"codeMatiere"`
	Name string `json:"nomNetMatiere"`
}

// EvalType represents an evaluation type option (e.g. DST, Devoir Maison).
type EvalType struct {
	Code int
	Name string
}

// Devoir represents an existing exam/assignment in NetYParéo.
type Devoir struct {
	Code      int
	Theme     string
	GroupName string
	DateFR    string
}

// DevoirInput holds fields required to create an assignment in NetYParéo.
type DevoirInput struct {
	GroupID         int
	PeriodID        int
	SubjectID       int
	EvalTypeID      int
	Coefficient     string
	DateFR          string
	PublishDateFR   string
	Theme           string
}

// StudentGrade represents one student row on the devoir notes form.
type StudentGrade struct {
	NoteID       int
	StudentID    int
	StudentName  string
	Value        string
	AbsenceCode  string
}

// GradeUpdate holds the desired grade/absence update for one student note ID.
type GradeUpdate struct {
	NoteID      int
	Value       string
	AbsenceCode string
}

// CSVGradeRow represents one parsed row from a multi-class/multi-devoir CSV.
type CSVGradeRow struct {
	Line           int
	ClassRef       string
	DevoirRef      string
	SubjectRef     string
	EvalTypeCode   int
	Coefficient    string
	DateFR         string
	StudentName    string
	StudentID      int
	Grade          string
	AbsenceCode    string
}

// GradeBatch groups CSV rows belonging to a single (class, devoir) target.
type GradeBatch struct {
	ClassRef     string
	DevoirRef    string
	SubjectRef   string
	EvalTypeCode int
	Coefficient  string
	DateFR       string
	Rows         []CSVGradeRow
}

// BatchResult summarizes the outcome of importing one GradeBatch.
type BatchResult struct {
	ClassRef  string
	DevoirRef string
	DevoirID  int
	Matched   int
	Unmatched []string
	Created   bool
	DryRun    bool
	Err       error
}

// FormatTimeRange formats start minute and duration into "HHhMM - HHhMM".
func FormatTimeRange(startMin, durationMin int) string {
	endMin := startMin + durationMin
	return fmt.Sprintf(
		"%02dh%02d - %02dh%02d",
		startMin/60, startMin%60,
		endMin/60, endMin%60,
	)
}

// ValidateDateFR checks that dateStr matches JJ/MM/AAAA.
func ValidateDateFR(dateStr string) error {
	trimmed := strings.TrimSpace(dateStr)
	if _, err := time.Parse("02/01/2006", trimmed); err != nil {
		return fmt.Errorf("date invalide %q (attendu JJ/MM/AAAA)", dateStr)
	}
	return nil
}

// ParseGrade validates and formats a grade string (accepts ',' or '.') into [0, 20].
func ParseGrade(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	normalized := strings.ReplaceAll(trimmed, ",", ".")
	val, err := strconv.ParseFloat(normalized, 64)
	if err != nil {
		return "", fmt.Errorf("note invalide %q", raw)
	}
	if val < 0 || val > 20 {
		return "", fmt.Errorf("note hors bornes [0, 20]: %s", raw)
	}
	return fmt.Sprintf("%.2f", val), nil
}

// NormalizeName strips diacritics, lowercases, and collapses whitespace.
func NormalizeName(raw string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	cleaned, _, err := transform.String(t, strings.TrimSpace(raw))
	if err != nil {
		cleaned = strings.TrimSpace(raw)
	}
	fields := strings.Fields(strings.ToLower(cleaned))
	return strings.Join(fields, " ")
}
