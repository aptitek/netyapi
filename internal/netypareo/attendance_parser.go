package netypareo

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/aptitek/netyapi/internal/domain"
	"golang.org/x/net/html"
)

type appreciationResponse struct {
	Status string `json:"status"`
	Data   struct {
		Warning         string `json:"warning"`
		MoyenneGenerale string `json:"moyenneGenerale"`
		ListeApprenants []struct {
			IsModifiable bool `json:"isModifiable"`
			Apprenant    struct {
				Code      int    `json:"code"`
				NomPrenom string `json:"nomPrenom"`
			} `json:"apprenant"`
			Inscription struct {
				Code int `json:"code"`
			} `json:"inscription"`
			Statut struct {
				Nom string `json:"nom"`
			} `json:"statut"`
			Moyenne struct {
				FormattedValue string  `json:"formattedValue"`
				Rang           string  `json:"rang"`
				Appreciation   *string `json:"appreciation"`
			} `json:"moyenne"`
		} `json:"listeApprenants"`
	} `json:"data"`
}

// ParseAppreciationTable parses the JSON returned by POST /evaluation/appreciations-matiere/tableau/.
func ParseAppreciationTable(rawJSON string) (string, []domain.AppreciationRow, error) {
	var resp appreciationResponse
	if err := json.Unmarshal([]byte(rawJSON), &resp); err != nil {
		return "", nil, fmt.Errorf("decodage appreciations JSON: %w", err)
	}
	if resp.Status != "success" {
		return "", nil, fmt.Errorf("statut appreciations inattendu: %q", resp.Status)
	}
	rows := make([]domain.AppreciationRow, 0, len(resp.Data.ListeApprenants))
	for _, item := range resp.Data.ListeApprenants {
		appr := ""
		if item.Moyenne.Appreciation != nil {
			appr = strings.TrimSpace(*item.Moyenne.Appreciation)
		}
		rows = append(rows, domain.AppreciationRow{
			StudentID:     item.Apprenant.Code,
			InscriptionID: item.Inscription.Code,
			StudentName:   strings.TrimSpace(item.Apprenant.NomPrenom),
			Average:       strings.TrimSpace(item.Moyenne.FormattedValue),
			Rank:          strings.TrimSpace(item.Moyenne.Rang),
			Status:        strings.TrimSpace(item.Statut.Nom),
			Modifiable:    item.IsModifiable,
			FieldName:     fmt.Sprintf("appreciation[%d]", item.Inscription.Code),
			Appreciation:  appr,
		})
	}
	return "", rows, nil
}

// ParseAppreciationSaveResponse validates the JSON returned by /evaluation/appreciations-matiere/save/.
func ParseAppreciationSaveResponse(rawJSON string) error {
	var resp struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal([]byte(rawJSON), &resp); err != nil {
		return fmt.Errorf("decodage reponse sauvegarde appreciations: %w", err)
	}
	if resp.Status != "success" {
		return fmt.Errorf("echec sauvegarde appreciations (status=%q)", resp.Status)
	}
	return nil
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
