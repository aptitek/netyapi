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

func runWithClient(cdpURL string, timeout time.Duration, fn func(context.Context, *netypareo.Client) error) error {
	client, cleanup, err := connectClient(cdpURL)
	if err != nil {
		return err
	}
	defer cleanup()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return fn(ctx, client)
}

func emitResult(asJSON bool, payload any, humanMsg string) error {
	if asJSON {
		return writeJSON(os.Stdout, payload)
	}
	fmt.Println(humanMsg)
	return nil
}

type cdtFlags struct {
	input   domain.CahierTexteInput
	getOnly bool
	asJSON  bool
}

func runFlagCommand(
	name string,
	args []string,
	timeout time.Duration,
	bind func(*flag.FlagSet) func(context.Context, *netypareo.Client) error,
) error {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	cdpURL := fs.String("cdp", envOrDefault("NETYAPI_CDP_URL", defaultCDPURL), "URL Chrome CDP")
	execFn := bind(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	return runWithClient(*cdpURL, timeout, execFn)
}

func runCDT(args []string) error {
	var opts cdtFlags
	return runFlagCommand("cdt", args, 15*time.Second, func(fs *flag.FlagSet) func(context.Context, *netypareo.Client) error {
		fs.IntVar(&opts.input.SessionID, "seance", 0, "codeSeance")
		fs.IntVar(&opts.input.CahierID, "cahier", 0, "code_net_cahier existant (optionnel pour mise a jour)")
		fs.BoolVar(&opts.getOnly, "get", false, "Lire les cahiers de textes existants de la seance")
		fs.StringVar(&opts.input.Title, "title", "", "Titre du cahier de textes")
		fs.StringVar(&opts.input.Content, "content", "", "Contenu du cahier de textes")
		fs.BoolVar(&opts.asJSON, "json", false, "Sortie JSON structuree")
		return func(ctx context.Context, client *netypareo.Client) error {
			return executeCDT(ctx, client, opts)
		}
	})
}

func executeCDT(ctx context.Context, client *netypareo.Client, opts cdtFlags) error {
	if opts.getOnly {
		return printSessionCahiers(ctx, client, opts.input.SessionID, opts.asJSON)
	}
	id, err := client.SaveCahierTexte(ctx, opts.input)
	if err != nil {
		return err
	}
	return emitResult(opts.asJSON, map[string]int{"code_net_cahier": id}, fmt.Sprintf("Cahier de textes enregistre: code_net_cahier=%d", id))
}

func printSessionCahiers(ctx context.Context, client *netypareo.Client, sessionID int, asJSON bool) error {
	cahiers, err := netypareo.ListSessionCahiers(ctx, client, sessionID)
	if err != nil {
		return err
	}
	if asJSON {
		return writeJSON(os.Stdout, map[string]any{"session_id": sessionID, "cahiers": cahiers})
	}
	for _, c := range cahiers {
		fmt.Printf("#%d  %s\n", c.CahierID, c.Title)
	}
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
	return runWithClient(*cdpURL, 20*time.Second, func(ctx context.Context, client *netypareo.Client) error {
		id, err := client.CreateDevoir(ctx, domain.DevoirInput{
			GroupID: *groupID, PeriodID: *periodID, SubjectID: *subjectID, DateFR: *dateFR, Theme: *theme,
		})
		if err != nil {
			return err
		}
		return emitResult(*asJSON, map[string]int{"code_devoir": id}, fmt.Sprintf("Devoir cree: codeDevoir=%d", id))
	})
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
	return runWithClient(*cdpURL, 60*time.Second, func(ctx context.Context, client *netypareo.Client) error {
		results, err := netypareo.ImportBatches(ctx, client, batches, netypareo.ImportOptions{
			DryRun: *dryRun, CreateMissing: *createMissing,
		})
		if err != nil {
			return err
		}
		if *asJSON {
			return writeJSON(os.Stdout, map[string]any{"dry_run": *dryRun, "results": results})
		}
		printBatchResults(results)
		return nil
	})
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
