package csvimport

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/aptitek/netyapi/internal/domain"
)

const (
	defaultEvalTypeCode = 4
	defaultCoefficient  = "1"
)

type rowContext struct {
	cols          map[string]int
	defaultDateFR string
}

// ParseCSV parses a multi-class, multi-devoir CSV stream into ordered GradeBatches.
func ParseCSV(raw []byte, defaultDateFR string) ([]domain.GradeBatch, error) {
	trimmed := bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	reader := csv.NewReader(bytes.NewReader(trimmed))
	reader.Comma = detectDelimiter(trimmed)
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true

	headers, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("lecture en-tete CSV: %w", err)
	}
	cols, err := mapColumns(headers)
	if err != nil {
		return nil, err
	}
	return readAndGroupRows(reader, rowContext{cols: cols, defaultDateFR: defaultDateFR})
}

func detectDelimiter(content []byte) rune {
	firstLine := string(content)
	if idx := strings.IndexByte(firstLine, '\n'); idx >= 0 {
		firstLine = firstLine[:idx]
	}
	if strings.Count(firstLine, ";") > strings.Count(firstLine, ",") {
		return ';'
	}
	return ','
}

func mapColumns(headers []string) (map[string]int, error) {
	cols := make(map[string]int, len(headers))
	for i, h := range headers {
		key := strings.ReplaceAll(domain.NormalizeName(h), " ", "_")
		cols[key] = i
	}
	if _, ok := cols["classe"]; !ok {
		return nil, fmt.Errorf("colonne obligatoire manquante: classe")
	}
	if _, ok := cols["devoir"]; !ok {
		return nil, fmt.Errorf("colonne obligatoire manquante: devoir")
	}
	_, hasName := cols["apprenant"]
	_, hasID := cols["code_apprenant"]
	if !hasName && !hasID {
		return nil, fmt.Errorf("colonne obligatoire manquante: apprenant ou code_apprenant")
	}
	return cols, nil
}

type batchAccumulator struct {
	seen       map[string]int
	batchIndex map[string]int
	batches    []domain.GradeBatch
}

func readAndGroupRows(reader *csv.Reader, rctx rowContext) ([]domain.GradeBatch, error) {
	acc := &batchAccumulator{
		seen:       make(map[string]int),
		batchIndex: make(map[string]int),
	}

	for lineNum := 2; ; lineNum++ {
		rec, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("ligne %d: %w", lineNum, err)
		}
		if isEmptyRecord(rec) {
			continue
		}
		if err := acc.ingest(rec, rctx, lineNum); err != nil {
			return nil, err
		}
	}
	if len(acc.batches) == 0 {
		return nil, fmt.Errorf("aucune ligne de note trouvee dans le CSV")
	}
	return acc.batches, nil
}

func (a *batchAccumulator) ingest(rec []string, rctx rowContext, lineNum int) error {
	row, err := parseRow(rec, rctx, lineNum)
	if err != nil {
		return err
	}
	if err := registerUnique(a.seen, row); err != nil {
		return err
	}
	a.batches = appendToBatch(a.batches, a.batchIndex, row)
	return nil
}

func parseRow(rec []string, rctx rowContext, lineNum int) (domain.CSVGradeRow, error) {
	classRef := cell(rec, rctx.cols, "classe")
	devoirRef := cell(rec, rctx.cols, "devoir")
	if classRef == "" || devoirRef == "" {
		return domain.CSVGradeRow{}, fmt.Errorf("ligne %d: classe et devoir requis", lineNum)
	}
	studentName, studentID, err := parseStudentIdentity(rec, rctx.cols, lineNum)
	if err != nil {
		return domain.CSVGradeRow{}, err
	}
	grade, err := domain.ParseGrade(cell(rec, rctx.cols, "note"))
	if err != nil {
		return domain.CSVGradeRow{}, fmt.Errorf("ligne %d: %w", lineNum, err)
	}
	dateFR, evalType, coeff, err := parseRowMeta(rec, rctx, lineNum)
	if err != nil {
		return domain.CSVGradeRow{}, err
	}
	return domain.CSVGradeRow{
		Line:         lineNum,
		ClassRef:     classRef,
		DevoirRef:    devoirRef,
		SubjectRef:   cell(rec, rctx.cols, "matiere"),
		EvalTypeCode: evalType,
		Coefficient:  coeff,
		DateFR:       dateFR,
		StudentName:  studentName,
		StudentID:    studentID,
		Grade:        grade,
		AbsenceCode:  cell(rec, rctx.cols, "motif_absence"),
	}, nil
}

func parseStudentIdentity(rec []string, cols map[string]int, lineNum int) (string, int, error) {
	name := cell(rec, cols, "apprenant")
	id, err := parseOptionalInt(cell(rec, cols, "code_apprenant"), "code_apprenant", lineNum)
	if err != nil {
		return "", 0, err
	}
	if name == "" && id == 0 {
		return "", 0, fmt.Errorf("ligne %d: apprenant ou code_apprenant requis", lineNum)
	}
	return name, id, nil
}

func parseRowMeta(rec []string, rctx rowContext, lineNum int) (string, int, string, error) {
	dateFR := cell(rec, rctx.cols, "date_devoir")
	if dateFR == "" {
		dateFR = rctx.defaultDateFR
	}
	if dateFR != "" {
		if err := domain.ValidateDateFR(dateFR); err != nil {
			return "", 0, "", fmt.Errorf("ligne %d: %w", lineNum, err)
		}
	}
	evalType, err := parseOptionalInt(cell(rec, rctx.cols, "type_evaluation"), "type_evaluation", lineNum)
	if err != nil {
		return "", 0, "", err
	}
	if evalType == 0 {
		evalType = defaultEvalTypeCode
	}
	coeff := cell(rec, rctx.cols, "coefficient")
	if coeff == "" {
		coeff = defaultCoefficient
	}
	return dateFR, evalType, coeff, nil
}

func registerUnique(seen map[string]int, row domain.CSVGradeRow) error {
	studentKey := domain.NormalizeName(row.StudentName)
	if row.StudentID > 0 {
		studentKey = fmt.Sprintf("id:%d", row.StudentID)
	}
	key := strings.ToLower(row.ClassRef) + "|" + strings.ToLower(row.DevoirRef) + "|" + studentKey
	if prevLine, exists := seen[key]; exists {
		return fmt.Errorf("ligne %d: doublon pour %s / %s / %s (deja ligne %d)",
			row.Line, row.ClassRef, row.DevoirRef, row.StudentName, prevLine)
	}
	seen[key] = row.Line
	return nil
}

func appendToBatch(batches []domain.GradeBatch, index map[string]int, row domain.CSVGradeRow) []domain.GradeBatch {
	key := strings.ToLower(row.ClassRef) + "|" + strings.ToLower(row.DevoirRef)
	if idx, ok := index[key]; ok {
		batches[idx].Rows = append(batches[idx].Rows, row)
		return batches
	}
	index[key] = len(batches)
	return append(batches, domain.GradeBatch{
		ClassRef:     row.ClassRef,
		DevoirRef:    row.DevoirRef,
		SubjectRef:   row.SubjectRef,
		EvalTypeCode: row.EvalTypeCode,
		Coefficient:  row.Coefficient,
		DateFR:       row.DateFR,
		Rows:         []domain.CSVGradeRow{row},
	})
}

func cell(rec []string, cols map[string]int, name string) string {
	idx, ok := cols[name]
	if !ok || idx >= len(rec) {
		return ""
	}
	return strings.TrimSpace(rec[idx])
}

func parseOptionalInt(raw, field string, line int) (int, error) {
	if raw == "" {
		return 0, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return 0, fmt.Errorf("ligne %d: %s invalide (%q)", line, field, raw)
	}
	return v, nil
}

func isEmptyRecord(rec []string) bool {
	for _, field := range rec {
		if strings.TrimSpace(field) != "" {
			return false
		}
	}
	return true
}
