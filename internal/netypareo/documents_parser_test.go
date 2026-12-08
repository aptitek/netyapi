package netypareo

import "testing"

func TestParseCahierDocumentsAndSequenceModal(t *testing.T) {
	listHTML := `<table><tbody><tr class="table-row">
		<td></td>
		<td><a href="/index.php/document/telecharger/?fsParams=abc&amp;file=tok99" title="cours.pdf">cours.pdf</a></td>
		<td>Document PDF</td><td>-</td><td>FORMATEUR</td><td>08/12/2026</td>
	</tr></tbody></table>`

	docs, err := ParseCahierDocumentsTable(listHTML)
	if err != nil || len(docs) != 1 {
		t.Fatalf("expected 1 doc, got %+v (err=%v)", docs, err)
	}
	if docs[0].Name != "cours.pdf" || docs[0].FileToken != "tok99" || docs[0].Type != "Document PDF" {
		t.Fatalf("unexpected doc: %+v", docs[0])
	}

	modalHTML := `<form action="/index.php/pedagogie/cahier-de-textes/recopier-docs/"><input class="js-chkbx-docs" name="docs[]" value="42" title="slides.pdf"/></form>`
	action, seqDocs, err := ParseSequenceDocsModal(modalHTML)
	if err != nil || action == "" || len(seqDocs) != 1 || seqDocs[0].Value != "42" {
		t.Fatalf("unexpected modal parse: action=%q docs=%+v err=%v", action, seqDocs, err)
	}
}
