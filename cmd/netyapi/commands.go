package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/aptitek/netyapi/internal/csvimport"
	"github.com/aptitek/netyapi/internal/domain"
	"github.com/aptitek/netyapi/internal/netypareo"
)

func runCDT(args []string) error {
	fs := flag.NewFlagSet("cdt", flag.ContinueOnError)
	cdpURL := fs.String("cdp", envOrDefault("NETYAPI_CDP_URL", defaultCDPURL), "URL Chrome CDP")
	seance := fs.Int("seance", 0, "codeSeance")
	title := fs.String("title", "", "Titre du cahier de textes")
	content := fs.String("content", "", "Contenu du cahier de textes")
	asJSON := fs.Bool("json", false, "Sortie JSON structuree")
	if err := fs.Parse(args); err != nil {
		return err
	}
	client, cleanup, err := connectClient(*cdpURL)
	if err != nil {
		return err
	}
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	id, err := client.SaveCahierTexte(ctx, domain.CahierTexteInput{
		SessionID: *seance,
		Title:     *title,
		Content:   *content,
	})
	if err != nil {
		return err
	}
	if *asJSON {
		return writeJSON(os.Stdout, map[string]int{"code_net_cahier": id})
	}
	fmt.Printf("Cahier de textes enregistre: code_net_cahier=%d\n", id)
	return nil
}

func runDevoir(args []string) error {
	fs := flag.NewFlagSet("devoir", flag.ContinueOnError)
	cdpURL := fs.String("cdp", envOrDefault("NETYAPI_CDP_URL", defaultCDPURL), "URL Chrome CDP")
	groupID := fs.Int("group", 0, "codeGroupe")
	periodID := fs.Int("period", 0, "codePeriodeEvaluation")
	subjectID := fs.Int("subject", 0, "codeMatiere")
	dateFR := fs.String("date", time.Now().Format("02/01/2006"), "Date JJ/MM/AAAA")
	theme := fs.String("theme", "", "Theme du devoir")
	asJSON := fs.Bool("json", false, "Sortie JSON structuree")
	if err := fs.Parse(args); err != nil {
		return err
	}
	client, cleanup, err := connectClient(*cdpURL)
	if err != nil {
		return err
	}
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	id, err := client.CreateDevoir(ctx, domain.DevoirInput{
		GroupID:   *groupID,
		PeriodID:  *periodID,
		SubjectID: *subjectID,
		DateFR:    *dateFR,
		Theme:     *theme,
	})
	if err != nil {
		return err
	}
	if *asJSON {
		return writeJSON(os.Stdout, map[string]int{"code_devoir": id})
	}
	fmt.Printf("Devoir cree: codeDevoir=%d\n", id)
	return nil
}

func runImportCSV(args []string) error {
	fs := flag.NewFlagSet("import-csv", flag.ContinueOnError)
	cdpURL := fs.String("cdp", envOrDefault("NETYAPI_CDP_URL", defaultCDPURL), "URL Chrome CDP")
	dryRun := fs.Bool("dry-run", false, "Simuler sans ecrire sur NetYPareo")
	createMissing := fs.Bool("create-missing", false, "Creer automatiquement les devoirs manquants")
	asJSON := fs.Bool("json", false, "Sortie JSON structuree")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() < 1 {
		return fmt.Errorf("usage: netyapi import-csv [--dry-run] [--create-missing] [--json] <fichier.csv>")
	}
	raw, err := os.ReadFile(fs.Arg(0))
	if err != nil {
		return err
	}
	batches, err := csvimport.ParseCSV(raw, time.Now().Format("02/01/2006"))
	if err != nil {
		return err
	}
	client, cleanup, err := connectClient(*cdpURL)
	if err != nil {
		return err
	}
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	results, err := netypareo.ImportBatches(ctx, client, batches, netypareo.ImportOptions{
		DryRun:        *dryRun,
		CreateMissing: *createMissing,
	})
	if err != nil {
		return err
	}
	if *asJSON {
		return writeJSON(os.Stdout, map[string]any{"dry_run": *dryRun, "results": results})
	}
	printBatchResults(results)
	return nil
}

func printBatchResults(results []domain.BatchResult) {
	for _, r := range results {
		if r.Err != nil {
			fmt.Printf("[ERR] %s / %s : %v\n", r.ClassRef, r.DevoirRef, r.Err)
			continue
		}
		fmt.Printf("[OK]  %s / %s (devoir #%d) : %d notes (non trouves: %d)\n",
			r.ClassRef, r.DevoirRef, r.DevoirID, r.Matched, len(r.Unmatched))
	}
}
