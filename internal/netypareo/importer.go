package netypareo

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/aptitek/netyapi/internal/csvimport"
	"github.com/aptitek/netyapi/internal/domain"
)

// ImportOptions controls multi-class/multi-devoir CSV import execution.
type ImportOptions struct {
	DryRun        bool
	CreateMissing bool
}

type batchRunner struct {
	client *Client
	groups []domain.Group
	opts   ImportOptions
}

// ImportBatches executes a list of GradeBatches across multiple classes and devoirs.
func ImportBatches(
	ctx context.Context,
	client *Client,
	batches []domain.GradeBatch,
	opts ImportOptions,
) ([]domain.BatchResult, error) {
	_, groups, _, err := client.LoadDevoirFormData(ctx)
	if err != nil {
		return nil, fmt.Errorf("chargement groupes: %w", err)
	}
	runner := batchRunner{client: client, groups: groups, opts: opts}
	results := make([]domain.BatchResult, 0, len(batches))
	for _, batch := range batches {
		results = append(results, runner.runBatch(ctx, batch))
	}
	return results, nil
}

func (r batchRunner) runBatch(ctx context.Context, batch domain.GradeBatch) domain.BatchResult {
	res := domain.BatchResult{
		ClassRef:  batch.ClassRef,
		DevoirRef: batch.DevoirRef,
		DryRun:    r.opts.DryRun,
	}
	group, ok := resolveGroup(r.groups, batch.ClassRef)
	if !ok {
		res.Err = fmt.Errorf("classe introuvable: %q", batch.ClassRef)
		return res
	}
	devoirID, created, err := r.resolveOrCreateDevoir(ctx, group, batch)
	if err != nil {
		res.Err = err
		return res
	}
	res.DevoirID = devoirID
	res.Created = created
	if r.opts.DryRun && devoirID == 0 {
		res.Matched = len(batch.Rows)
		return res
	}
	return r.applyGrades(ctx, res, batch.Rows)
}

func (r batchRunner) applyGrades(
	ctx context.Context,
	res domain.BatchResult,
	rows []domain.CSVGradeRow,
) domain.BatchResult {
	csrf, slots, err := r.client.LoadDevoirNotes(ctx, res.DevoirID)
	if err != nil {
		res.Err = fmt.Errorf("chargement notes devoir %d: %w", res.DevoirID, err)
		return res
	}
	updates, unmatched := csvimport.MatchStudents(rows, slots)
	res.Matched = len(updates)
	res.Unmatched = unmatched
	if r.opts.DryRun || len(updates) == 0 {
		return res
	}
	merged := mergeUpdates(slots, updates)
	if err := r.client.SaveDevoirNotes(ctx, res.DevoirID, csrf, merged); err != nil {
		res.Err = err
	}
	return res
}

func (r batchRunner) resolveOrCreateDevoir(
	ctx context.Context,
	group domain.Group,
	batch domain.GradeBatch,
) (int, bool, error) {
	if id, err := strconv.Atoi(strings.TrimSpace(batch.DevoirRef)); err == nil && id > 0 {
		return id, false, nil
	}
	if !r.opts.CreateMissing {
		return 0, false, fmt.Errorf("devoir %q non numerique (activez --create-missing pour le creer)", batch.DevoirRef)
	}
	if r.opts.DryRun {
		return 0, true, nil
	}
	return r.createMissingDevoir(ctx, group, batch)
}

func (r batchRunner) createMissingDevoir(
	ctx context.Context,
	group domain.Group,
	batch domain.GradeBatch,
) (int, bool, error) {
	periods, err := r.client.ListPeriods(ctx, group.Code)
	if err != nil || len(periods) == 0 {
		return 0, false, fmt.Errorf("aucune periode ouverte pour %s: %w", group.Name, err)
	}
	periodID := periods[0].Code
	subjects, err := r.client.ListSubjects(ctx, group.Code, periodID)
	if err != nil || len(subjects) == 0 {
		return 0, false, fmt.Errorf("aucune matiere pour %s: %w", group.Name, err)
	}
	subj, ok := resolveSubject(subjects, batch.SubjectRef)
	if !ok {
		return 0, false, fmt.Errorf("matiere introuvable: %q", batch.SubjectRef)
	}
	id, err := r.client.CreateDevoir(ctx, domain.DevoirInput{
		GroupID:     group.Code,
		PeriodID:    periodID,
		SubjectID:   subj.Code,
		EvalTypeID:  batch.EvalTypeCode,
		Coefficient: batch.Coefficient,
		DateFR:      batch.DateFR,
		Theme:       batch.DevoirRef,
	})
	return id, err == nil, err
}

func resolveGroup(groups []domain.Group, ref string) (domain.Group, bool) {
	trimmed := strings.TrimSpace(ref)
	if id, err := strconv.Atoi(trimmed); err == nil {
		for _, g := range groups {
			if g.Code == id {
				return g, true
			}
		}
	}
	norm := domain.NormalizeName(trimmed)
	for _, g := range groups {
		if domain.NormalizeName(g.Name) == norm || domain.NormalizeName(g.ShortName) == norm {
			return g, true
		}
	}
	return domain.Group{}, false
}

func resolveSubject(subjects []domain.Subject, ref string) (domain.Subject, bool) {
	trimmed := strings.TrimSpace(ref)
	if trimmed == "" && len(subjects) > 0 {
		return subjects[0], true
	}
	if subj, ok := findSubjectByID(subjects, trimmed); ok {
		return subj, true
	}
	return findSubjectByName(subjects, trimmed)
}

func findSubjectByID(subjects []domain.Subject, raw string) (domain.Subject, bool) {
	id, err := strconv.Atoi(raw)
	if err != nil {
		return domain.Subject{}, false
	}
	for _, s := range subjects {
		if s.Code == id {
			return s, true
		}
	}
	return domain.Subject{}, false
}

func findSubjectByName(subjects []domain.Subject, raw string) (domain.Subject, bool) {
	norm := domain.NormalizeName(raw)
	for _, s := range subjects {
		if strings.Contains(domain.NormalizeName(s.Name), norm) {
			return s, true
		}
	}
	return domain.Subject{}, false
}

func mergeUpdates(existing []domain.StudentGrade, incoming []domain.GradeUpdate) []domain.GradeUpdate {
	byNote := make(map[int]domain.GradeUpdate, len(existing))
	for _, slot := range existing {
		byNote[slot.NoteID] = domain.GradeUpdate{
			NoteID:      slot.NoteID,
			Value:       slot.Value,
			AbsenceCode: slot.AbsenceCode,
		}
	}
	for _, upd := range incoming {
		byNote[upd.NoteID] = upd
	}
	merged := make([]domain.GradeUpdate, 0, len(byNote))
	for _, slot := range existing {
		merged = append(merged, byNote[slot.NoteID])
	}
	return merged
}
