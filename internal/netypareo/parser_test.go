package netypareo

import "testing"

func TestParseTeacherIDAndPlanning(t *testing.T) {
	html := `<script>var typeRessource = 93500; var codeRessource = 100001;</script>`
	id, err := ParseTeacherID(html)
	if err != nil || id != 100001 {
		t.Fatalf("expected 100001, got %d (err=%v)", id, err)
	}

	dayJSON := `{"semaines":[{"ressources":[{"seances":[{"code":300001,"libelle":"DOCKER","minuteDebut":540,"duree":240,"detail":["MIA4"],"icones":[{"libelle":"Cahier de textes saisi"}],"metadatas":{"codeMatiere":4688,"codesGroupes":[200001]}}]}]}]}`
	sessions, err := ParsePlanningDaySessions(dayJSON, "04/01/2027")
	if err != nil || len(sessions) != 1 {
		t.Fatalf("expected 1 session, got %d (err=%v)", len(sessions), err)
	}
	if !sessions[0].HasCahier || sessions[0].Code != 300001 {
		t.Fatalf("unexpected session: %+v", sessions[0])
	}
}

func TestParsePeriodsFiltersInvalid(t *testing.T) {
	raw := `{"PERIODES_DISPONIBLES":[{"codePeriodeEvaluation":23,"nomPeriodeEvaluation":"25-26"},{"codePeriodeEvaluation":25,"nomPeriodeEvaluation":"26-27"}],"PERIODES_VERROUILLEES":[],"PERIODES_INVALIDES":[{"codePeriodeEvaluation":25}]}`
	periods, err := ParsePeriods(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(periods) != 1 || periods[0].Code != 23 {
		t.Fatalf("expected only period 23, got %+v", periods)
	}
}

func TestParseNotesFormAndCreatedDevoirID(t *testing.T) {
	formHTML := `<form id="formulaireNotes">
		<input type="hidden" name="antiCSRFToken" value="tok123"/>
		<div class="table-polymorph-row-inner">
			<a class="js-btn-apprenant" data-code-apprenant="600001">DUPONT <br/> Alice</a>
			<input name="valeurNotes[700001]" value="18.00"/>
			<select name="codeMotifAbsences[700001]"><option value="">-</option><option value="60" selected>Abs</option></select>
		</div>
	</form>`

	csrf, rows, err := ParseNotesForm(formHTML)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if csrf != "tok123" || len(rows) != 1 {
		t.Fatalf("unexpected csrf=%s rows=%+v", csrf, rows)
	}
	if rows[0].StudentID != 600001 || rows[0].NoteID != 700001 || rows[0].AbsenceCode != "60" {
		t.Fatalf("unexpected parsed row: %+v", rows[0])
	}

	devID, err := ParseCreatedDevoirID("https://ecole-ipssi.ymag.cloud/index.php/evaluation/devoir/notes/editer/400001/")
	if err != nil || devID != 400001 {
		t.Fatalf("expected 400001, got %d (err=%v)", devID, err)
	}
}
