package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/aptitek/netyapi/internal/cdp"
	"github.com/aptitek/netyapi/internal/csvimport"
	"github.com/aptitek/netyapi/internal/domain"
	"github.com/aptitek/netyapi/internal/netypareo"
	"github.com/aptitek/netyapi/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
)

const (
	defaultCDPURL  = "http://127.0.0.1:9222"
	defaultHost    = "ymag.cloud"
	defaultBaseURL = "https://ecole-ipssi.ymag.cloud/index.php"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "Erreur: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 || args[0] == "tui" {
		return runTUI(restArgs(args))
	}
	switch args[0] {
	case "chrome":
		return runChrome(args[1:])
	case "cdt":
		return runCDT(args[1:])
	case "devoir":
		return runDevoir(args[1:])
	case "import-csv":
		return runImportCSV(args[1:])
	case "-h", "--help", "help":
		printUsage()
		return nil
	default:
		return fmt.Errorf("commande inconnue %q (essayez: tui, chrome, cdt, devoir, import-csv)", args[0])
	}
}

func runTUI(args []string) error {
	fs := flag.NewFlagSet("tui", flag.ContinueOnError)
	cdpURL := fs.String("cdp", envOrDefault("NETYAPI_CDP_URL", defaultCDPURL), "URL Chrome CDP")
	host := fs.String("host", defaultHost, "Filtre domaine onglet NetYPareo")
	if err := fs.Parse(args); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn, err := cdp.Connect(ctx, *cdpURL, *host)
	if err != nil {
		return err
	}
	defer conn.Close()

	prog := tea.NewProgram(tui.NewModel(netypareo.NewClient(conn)), tea.WithAltScreen())
	_, err = prog.Run()
	return err
}

func runChrome(args []string) error {
	fs := flag.NewFlagSet("chrome", flag.ContinueOnError)
	baseURL := fs.String("url", defaultBaseURL, "URL NetYPareo")
	port := fs.Int("port", 9222, "Port remote debugging CDP")
	if err := fs.Parse(args); err != nil {
		return err
	}
	bin, err := cdp.FindChromeBinary()
	if err != nil {
		return err
	}
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		cacheDir = os.TempDir()
	}
	profileDir := filepath.Join(cacheDir, "netyapi-chrome")
	cmd := exec.Command(bin,
		fmt.Sprintf("--remote-debugging-port=%d", *port),
		"--user-data-dir="+profileDir,
		*baseURL,
	)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("lancement Chrome: %w", err)
	}
	fmt.Printf("Chrome lance (PID %d) sur port CDP %d. Connectez-vous puis lancez 'netyapi tui'.\n", cmd.Process.Pid, *port)
	return nil
}

func runCDT(args []string) error {
	fs := flag.NewFlagSet("cdt", flag.ContinueOnError)
	cdpURL := fs.String("cdp", envOrDefault("NETYAPI_CDP_URL", defaultCDPURL), "URL Chrome CDP")
	seance := fs.Int("seance", 0, "codeSeance")
	title := fs.String("title", "", "Titre du cahier de textes")
	content := fs.String("content", "", "Contenu du cahier de textes")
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
	fmt.Printf("Devoir cree: codeDevoir=%d\n", id)
	return nil
}

func runImportCSV(args []string) error {
	fs := flag.NewFlagSet("import-csv", flag.ContinueOnError)
	cdpURL := fs.String("cdp", envOrDefault("NETYAPI_CDP_URL", defaultCDPURL), "URL Chrome CDP")
	dryRun := fs.Bool("dry-run", false, "Simuler sans ecrire sur NetYPareo")
	createMissing := fs.Bool("create-missing", false, "Creer automatiquement les devoirs manquants")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() < 1 {
		return fmt.Errorf("usage: netyapi import-csv [--dry-run] [--create-missing] <fichier.csv>")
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
	for _, r := range results {
		if r.Err != nil {
			fmt.Printf("[ERR] %s / %s : %v\n", r.ClassRef, r.DevoirRef, r.Err)
			continue
		}
		fmt.Printf("[OK]  %s / %s (devoir #%d) : %d notes (non trouves: %d)\n",
			r.ClassRef, r.DevoirRef, r.DevoirID, r.Matched, len(r.Unmatched))
	}
	return nil
}

func connectClient(cdpURL string) (*netypareo.Client, func(), error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn, err := cdp.Connect(ctx, cdpURL, defaultHost)
	if err != nil {
		return nil, nil, err
	}
	var tr netypareo.Transport = conn
	cleanup := func() {
		if err := conn.Close(); err != nil {
			fmt.Fprintf(os.Stderr, "fermeture CDP: %v\n", err)
		}
	}
	return netypareo.NewClient(tr), cleanup, nil
}

func restArgs(args []string) []string {
	if len(args) > 1 {
		return args[1:]
	}
	return nil
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func printUsage() {
	fmt.Println("Usage: netyapi <tui|chrome|cdt|devoir|import-csv> [options]")
}
