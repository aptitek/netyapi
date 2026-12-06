package netypareo

import (
	"context"
	"strings"
	"testing"

	"github.com/aptitek/netyapi/internal/cdp"
	"github.com/aptitek/netyapi/internal/domain"
)

func TestImportBatchesPreservesExistingGradesAndUpdatesMatched(t *testing.T) {
	var savedBody string
	tr := &stubTransport{
		handler: func(req cdp.Request) (cdp.Response, error) {
			switch {
			case strings.Contains(req.Path, "/devoir/editer/"):
				return cdp.Response{Status: 200, Body: `<input name="antiCSRFToken" value="tok1"/><script>var groupesFI = [{"codeGroupe":200001,"nomGroupe":"[BDX] MIA4 28.1","abregeGroupe":"[BDX] MIA4"}];</script>`}, nil
			case strings.Contains(req.Path, "/notes/editer/400001/"):
				return cdp.Response{Status: 200, Body: `<form><input name="antiCSRFToken" value="tok2"/>
					<div class="table-polymorph-row-inner"><a class="js-btn-apprenant" data-code-apprenant="1">DUPONT Alice</a><input name="valeurNotes[10]" value="12.00"/><select name="codeMotifAbsences[10]"></select></div>
					<div class="table-polymorph-row-inner"><a class="js-btn-apprenant" data-code-apprenant="2">MARTIN Lea</a><input name="valeurNotes[11]" value="14.00"/><select name="codeMotifAbsences[11]"></select></div>
				</form>`}, nil
			case strings.Contains(req.Path, "/notes/modifier/"):
				savedBody = req.Body
				return cdp.Response{Status: 200}, nil
			default:
				return cdp.Response{Status: 404}, nil
			}
		},
	}

	batches := []domain.GradeBatch{
		{
			ClassRef:  "[BDX] MIA4 28.1",
			DevoirRef: "400001",
			Rows: []domain.CSVGradeRow{
				{StudentName: "DUPONT Alice", Grade: "18.50"},
			},
		},
	}

	results, err := ImportBatches(context.Background(), NewClient(tr), batches, ImportOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 1 || results[0].Err != nil || results[0].Matched != 1 {
		t.Fatalf("unexpected result: %+v", results)
	}
	if !strings.Contains(savedBody, "valeurNotes%5B10%5D=18.50") || !strings.Contains(savedBody, "valeurNotes%5B11%5D=14.00") {
		t.Fatalf("expected updated note 10 and preserved note 11, got: %s", savedBody)
	}
}
