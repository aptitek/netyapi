package csvimport

import (
	"testing"

	"github.com/aptitek/netyapi/internal/domain"
)

func TestMatchStudentsByIDAndSwappedAccentName(t *testing.T) {
	slots := []domain.StudentGrade{
		{NoteID: 101, StudentID: 600001, StudentName: "DUPONT Alice"},
		{NoteID: 102, StudentID: 600002, StudentName: "MARTIN Léa"},
	}
	rows := []domain.CSVGradeRow{
		{StudentID: 600001, StudentName: "Different", Grade: "19.00"},
		{StudentName: "lea martin", Grade: "16.50"},
		{StudentName: "INCONNU Paul", Grade: "10.00"},
	}

	updates, unmatched := MatchStudents(rows, slots)
	if len(updates) != 2 {
		t.Fatalf("expected 2 matched updates, got %d", len(updates))
	}
	if updates[0].NoteID != 101 || updates[0].Value != "19.00" {
		t.Fatalf("unexpected first update: %+v", updates[0])
	}
	if updates[1].NoteID != 102 || updates[1].Value != "16.50" {
		t.Fatalf("unexpected second update: %+v", updates[1])
	}
	if len(unmatched) != 1 || unmatched[0] != "INCONNU Paul" {
		t.Fatalf("expected unmatched INCONNU Paul, got %v", unmatched)
	}
}
