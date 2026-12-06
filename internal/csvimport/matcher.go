package csvimport

import (
	"fmt"
	"strings"

	"github.com/aptitek/netyapi/internal/domain"
)

// MatchStudents maps CSV grade rows onto NetYParéo StudentGrade form slots.
func MatchStudents(rows []domain.CSVGradeRow, formSlots []domain.StudentGrade) ([]domain.GradeUpdate, []string) {
	byID, byName := buildSlotIndexes(formSlots)
	var updates []domain.GradeUpdate
	var unmatched []string

	for _, row := range rows {
		slot, ok := findSlot(row, byID, byName)
		if !ok {
			unmatched = append(unmatched, unmatchedLabel(row))
			continue
		}
		updates = append(updates, domain.GradeUpdate{
			NoteID:      slot.NoteID,
			Value:       row.Grade,
			AbsenceCode: row.AbsenceCode,
		})
	}
	return updates, unmatched
}

func buildSlotIndexes(formSlots []domain.StudentGrade) (map[int]domain.StudentGrade, map[string]domain.StudentGrade) {
	byID := make(map[int]domain.StudentGrade, len(formSlots))
	byName := make(map[string]domain.StudentGrade, len(formSlots)*2)

	for _, slot := range formSlots {
		if slot.StudentID > 0 {
			byID[slot.StudentID] = slot
		}
		indexSlotName(byName, slot)
	}
	return byID, byName
}

func indexSlotName(byName map[string]domain.StudentGrade, slot domain.StudentGrade) {
	norm := domain.NormalizeName(slot.StudentName)
	if norm == "" {
		return
	}
	byName[norm] = slot
	if swapped := swapTwoWords(norm); swapped != "" {
		byName[swapped] = slot
	}
}

func unmatchedLabel(row domain.CSVGradeRow) string {
	if row.StudentName != "" {
		return row.StudentName
	}
	return fmt.Sprintf("id:%d", row.StudentID)
}

func findSlot(
	row domain.CSVGradeRow,
	byID map[int]domain.StudentGrade,
	byName map[string]domain.StudentGrade,
) (domain.StudentGrade, bool) {
	if row.StudentID > 0 {
		if slot, ok := byID[row.StudentID]; ok {
			return slot, true
		}
	}
	norm := domain.NormalizeName(row.StudentName)
	slot, ok := byName[norm]
	return slot, ok
}

func swapTwoWords(norm string) string {
	parts := strings.Fields(norm)
	if len(parts) != 2 {
		return ""
	}
	return parts[1] + " " + parts[0]
}
