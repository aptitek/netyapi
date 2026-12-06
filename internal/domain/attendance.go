package domain

import "fmt"

const (
	EmargementPresent      = 0
	EmargementRetard       = 1
	EmargementDepart       = 2
	EmargementRetardDepart = 3
	EmargementAbsent       = 4
)

// AppreciationRow represents one student's subject appreciation slot.
type AppreciationRow struct {
	StudentID     int    `json:"student_id"`
	InscriptionID int    `json:"inscription_id"`
	StudentName   string `json:"student_name"`
	Average       string `json:"average,omitempty"`
	Rank          string `json:"rank,omitempty"`
	Status        string `json:"status,omitempty"`
	Modifiable    bool   `json:"modifiable"`
	FieldName     string `json:"field_name"`
	Appreciation  string `json:"appreciation"`
}

// AppreciationSaveInput holds fields required to save subject appreciations.
type AppreciationSaveInput struct {
	GroupID   int
	PeriodID  int
	SubjectID int
	SessionID int
	CSRFToken string
	Entries   map[string]string
}

// AttendanceStudent represents one student row in an appel or emargement sheet.
type AttendanceStudent struct {
	StudentID   int    `json:"student_id"`
	StudentName string `json:"student_name"`
	Absent      bool   `json:"absent"`
	Disabled    bool   `json:"disabled"`
	LateMinutes int    `json:"late_minutes,omitempty"`
	MotifCode   string `json:"motif_code,omitempty"`
}

// AppelInput holds parameters to validate an attendance roll call (appel).
type AppelInput struct {
	SessionID int
	TeacherID int
	CSRFToken string
	AbsentIDs []int
	MotifCode string
}

// EmargementAction describes a single dematerialized attendance action.
type EmargementAction struct {
	SessionID   int
	StudentID   int
	Action      string
	DurationMin int
	MotifCode   string
}

// ValidateEmargementAction validates the requested emargement operation.
func ValidateEmargementAction(action EmargementAction) error {
	if action.SessionID <= 0 {
		return fmt.Errorf("codeSeance requis pour l'emargement")
	}
	switch action.Action {
	case "absent", "remove-absent", "retard", "remove-retard":
		if action.StudentID <= 0 {
			return fmt.Errorf("student_id requis pour l'action %q", action.Action)
		}
		return nil
	case "sign", "cancel":
		return nil
	default:
		return fmt.Errorf("action emargement inconnue %q (attendu: absent, remove-absent, retard, remove-retard, sign, cancel)", action.Action)
	}
}
