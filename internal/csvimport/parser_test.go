package csvimport

import (
	"strings"
	"testing"
)

func TestParseCSVMultiClassAndDevoir(t *testing.T) {
	input := strings.Join([]string{
		"classe;devoir;matiere;date_devoir;coefficient;apprenant;code_apprenant;note;motif_absence",
		"[BDX] MIA4 28.1;TP Docker;DOCKER ET KUBERNETES;06/12/2026;1;DUPONT Alice;600001;18,5;",
		"[BDX] MIA4 28.1;TP Docker;DOCKER ET KUBERNETES;06/12/2026;1;MARTIN Lea;;15;",
		"[LIL] MIA4 27.1;DST API;API EN PYTHON;07/12/2026;2;DUPONT Jean;;;60",
	}, "\n")

	batches, err := ParseCSV([]byte(input), "06/12/2026")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(batches) != 2 {
		t.Fatalf("expected 2 batches, got %d", len(batches))
	}
	if len(batches[0].Rows) != 2 {
		t.Fatalf("expected 2 rows in first batch, got %d", len(batches[0].Rows))
	}
	if batches[0].Rows[0].Grade != "18.50" {
		t.Fatalf("expected grade 18.50, got %s", batches[0].Rows[0].Grade)
	}
	if batches[1].Rows[0].AbsenceCode != "60" {
		t.Fatalf("expected absence code 60, got %s", batches[1].Rows[0].AbsenceCode)
	}
}

func TestParseCSVRejectsDuplicateAndOutOfRange(t *testing.T) {
	dup := "classe,devoir,apprenant,note\nG1,D1,Alice,14\nG1,D1,alice,15\n"
	if _, err := ParseCSV([]byte(dup), "06/12/2026"); err == nil {
		t.Fatal("expected duplicate row error")
	}

	badGrade := "classe,devoir,apprenant,note\nG1,D1,Alice,25\n"
	if _, err := ParseCSV([]byte(badGrade), "06/12/2026"); err == nil {
		t.Fatal("expected out-of-range grade error")
	}
}
