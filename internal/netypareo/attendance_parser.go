package netypareo

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/aptitek/netyapi/internal/domain"
	"golang.org/x/net/html"
)

// ParseAppreciationTable extracts antiCSRFToken and student appreciation textareas from HTML.
func ParseAppreciationTable(pageHTML string) (string, []domain.AppreciationRow, error) {
	return parsePolymorphRows(pageHTML, parseAppreciationRow)
}

func parseAppreciationRow(rowNode *html.Node) (domain.AppreciationRow, bool) {
	var row domain.AppreciationRow
	walkNodes(rowNode, func(n *html.Node) {
		if n.Type != html.ElementNode {
			return
		}
		if n.Data == "a" {
			if idStr := attr(n, "data-code-apprenant"); idStr != "" {
				if id, err := strconv.Atoi(idStr); err == nil {
					row.StudentID = id
				}
				row.StudentName = strings.Join(strings.Fields(textContent(n)), " ")
			}
		}
		if n.Data == "textarea" {
			if name := attr(n, "name"); name != "" {
				row.FieldName = name
				row.Appreciation = strings.TrimSpace(textContent(n))
			}
		}
	})
	return row, row.FieldName != ""
}

// ParseAppelPage extracts antiCSRFToken and attendance rows from /appel/saisir/planning/{codeSeance}/.
func ParseAppelPage(pageHTML string) (string, []domain.AttendanceStudent, error) {
	return parsePolymorphRows(pageHTML, parseAppelRow)
}

func parseAppelRow(rowNode *html.Node) (domain.AttendanceStudent, bool) {
	var st domain.AttendanceStudent
	walkNodes(rowNode, func(n *html.Node) {
		if n.Type != html.ElementNode {
			return
		}
		if idStr := attr(n, "data-code-apprenant"); idStr != "" {
			if id, err := strconv.Atoi(idStr); err == nil && st.StudentID == 0 {
				st.StudentID = id
			}
			if name := strings.TrimSpace(attr(n, "data-nom-apprenant")); name != "" {
				st.StudentName = name
			} else if st.StudentName == "" && n.Data == "a" {
				st.StudentName = strings.Join(strings.Fields(textContent(n)), " ")
			}
		}
		if attr(n, "data-button-appel-is-absent") == "1" {
			st.Absent = true
		}
		if attr(n, "data-button-appel-is-disabled") == "1" {
			st.Disabled = true
		}
	})
	return st, st.StudentID > 0
}

// ParseEmargementJSON parses JSON returned by /emargement-json/.
func ParseEmargementJSON(rawJSON string) ([]domain.AttendanceStudent, error) {
	var entries []struct {
		CodeApprenant int    `json:"codeApprenant"`
		Nom           string `json:"nom"`
		Prenom        string `json:"prenom"`
		IsAbsent      int    `json:"isAbsent"`
		DureeRetard   int    `json:"dureeRetard"`
	}
	if err := json.Unmarshal([]byte(rawJSON), &entries); err != nil {
		return nil, fmt.Errorf("decodage emargement JSON: %w", err)
	}
	out := make([]domain.AttendanceStudent, 0, len(entries))
	for _, e := range entries {
		out = append(out, domain.AttendanceStudent{
			StudentID:   e.CodeApprenant,
			StudentName: strings.TrimSpace(e.Nom + " " + e.Prenom),
			Absent:      e.IsAbsent == 1,
			LateMinutes: e.DureeRetard,
		})
	}
	return out, nil
}
