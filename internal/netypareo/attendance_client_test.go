package netypareo

import (
	"context"
	"strings"
	"testing"

	"github.com/aptitek/netyapi/internal/cdp"
	"github.com/aptitek/netyapi/internal/domain"
)

func newAttendanceStubClient() *Client {
	routes := map[string]cdp.Response{
		"/periode-ressource/lister/":      {Status: 200, Body: `{"PERIODES_DISPONIBLES":[{"codePeriodeEvaluation":25,"periodiciteEvaluation":{"codeSession":8}}],"PERIODES_VERROUILLEES":[],"PERIODES_INVALIDES":[]}`},
		"/appreciations-matiere/tableau/": {Status: 200, Body: `{"status":"success","data":{"listeApprenants":[{"isModifiable":true,"apprenant":{"code":600001,"nomPrenom":"DUPONT Alice"},"inscription":{"code":75001},"moyenne":{"formattedValue":"16,00","appreciation":"Bien"}}]}}`},
		"/appreciations-matiere/save/":    {Status: 200, Body: `{"status":"success"}`},
		"/appel/saisir/planning/300001/":  {Status: 200, Body: `<input name="antiCSRFToken" value="tokA"/><div class="table-polymorph-row-inner"><div data-code-apprenant="600001" data-nom-apprenant="DUPONT Alice" data-button-appel-is-absent="0"></div></div>`},
		"/appel/valider/planning/":        {Status: 200},
		"/emargement/absence/":            {Status: 200},
		"/personnel/accueil":              {Status: 200, Body: `var codeRessource = 100001;`},
		"/datepicker/infos/":              {Status: 200, Body: `{"jours":["04/01/2027"]}`},
		"/planning/jour/ajax/":            {Status: 200, Body: `{"semaines":[{"ressources":[{"seances":[{"code":300001,"libelle":"DOCKER","minuteDebut":540,"duree":240}]}]}]}`},
	}
	return NewClient(&stubTransport{
		handler: func(req cdp.Request) (cdp.Response, error) {
			for substr, resp := range routes {
				if strings.Contains(req.Path, substr) {
					return resp, nil
				}
			}
			return cdp.Response{Status: 404}, nil
		},
	})
}

func TestAppreciationsFlow(t *testing.T) {
	client := newAttendanceStubClient()
	ctx := context.Background()
	input := domain.AppreciationSaveInput{GroupID: 200001, PeriodID: 25, SubjectID: 4687}

	_, rows, err := LoadAppreciations(ctx, client, input)
	if err != nil || len(rows) != 1 {
		t.Fatalf("LoadAppreciations failed: rows=%+v err=%v", rows, err)
	}
	input.Entries = map[string]string{"app[1]": "Excellent"}
	if err := SaveAppreciations(ctx, client, input); err != nil {
		t.Fatalf("SaveAppreciations failed: %v", err)
	}
}

func TestAppelAndEmargementFlow(t *testing.T) {
	client := newAttendanceStubClient()
	ctx := context.Background()

	csrf, students, err := LoadAppel(ctx, client, 300001)
	if err != nil || csrf != "tokA" || len(students) != 1 {
		t.Fatalf("LoadAppel failed: csrf=%q students=%+v err=%v", csrf, students, err)
	}
	if err := SubmitAppel(ctx, client, domain.AppelInput{
		SessionID: 300001, TeacherID: 100001, CSRFToken: csrf, AbsentIDs: []int{600001},
	}); err != nil {
		t.Fatalf("SubmitAppel failed: %v", err)
	}
	if err := RunEmargement(ctx, client, domain.EmargementAction{
		SessionID: 300001, StudentID: 600001, Action: "absent", MotifCode: "60",
	}); err != nil {
		t.Fatalf("RunEmargement failed: %v", err)
	}
}

func TestExportPlanningICSFlow(t *testing.T) {
	client := newAttendanceStubClient()
	ics, count, err := ExportPlanningICS(context.Background(), client, ICSExportQuery{
		FromDash: "01-09-2026", ToDash: "30-06-2027", MaxDays: 5, CalName: "IPSSI",
	})
	if err != nil || count != 1 || !strings.Contains(ics, "BEGIN:VCALENDAR") {
		t.Fatalf("ExportPlanningICS failed: count=%d err=%v", count, err)
	}
}
