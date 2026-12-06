package netypareo

import "testing"

func TestParseAppreciationTable(t *testing.T) {
	raw := `{"status":"success","data":{"moyenneGenerale":"15,75","listeApprenants":[{"isModifiable":true,"apprenant":{"code":600001,"nomPrenom":"DUPONT Alice"},"inscription":{"code":75001},"statut":{"nom":""},"moyenne":{"formattedValue":"16,50","rang":"1er","appreciation":"Tres bon travail"}}]}}`

	_, rows, err := ParseAppreciationTable(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("expected 1 row, got %+v", rows)
	}
	if rows[0].StudentID != 600001 || rows[0].InscriptionID != 75001 || rows[0].FieldName != "appreciation[75001]" || rows[0].Appreciation != "Tres bon travail" {
		t.Fatalf("unexpected row: %+v", rows[0])
	}
	if err := ParseAppreciationSaveResponse(`{"status":"success"}`); err != nil {
		t.Fatalf("expected success save response, got %v", err)
	}
	if err := ParseAppreciationSaveResponse(`{"status":"error"}`); err == nil {
		t.Fatal("expected error for non-success save status")
	}
}

func TestParseAppelPageAndEmargementJSON(t *testing.T) {
	appelHTML := `<form id="form-saisie-appel"><input name="antiCSRFToken" value="csrfB"/>
		<div class="table-polymorph-row-inner">
			<a data-code-apprenant="600001">DUPONT Alice</a>
			<div data-code-apprenant="600001" data-nom-apprenant="DUPONT Alice" data-button-appel-is-absent="1" data-button-appel-is-disabled="0"></div>
		</div>
	</form>`

	csrf, students, err := ParseAppelPage(appelHTML)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if csrf != "csrfB" || len(students) != 1 || !students[0].Absent || students[0].StudentID != 600001 {
		t.Fatalf("unexpected appel result: csrf=%q students=%+v", csrf, students)
	}

	emJSON := `[{"codeApprenant":600002,"nom":"MARTIN","prenom":"Lea","isAbsent":0,"dureeRetard":15}]`
	emStudents, err := ParseEmargementJSON(emJSON)
	if err != nil || len(emStudents) != 1 || emStudents[0].LateMinutes != 15 {
		t.Fatalf("unexpected emargement JSON result: %+v (err=%v)", emStudents, err)
	}
}
