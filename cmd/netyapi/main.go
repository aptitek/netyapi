package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/aptitek/netyapi/internal/cdp"
	"github.com/aptitek/netyapi/internal/mcp"
	"github.com/aptitek/netyapi/internal/netypareo"
	"github.com/aptitek/netyapi/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
)

const (
	appVersion     = "0.4.1"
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
	handlers := map[string]func([]string) error{
		"chrome":        runChrome,
		"mcp":           runMCP,
		"schema":        runSchema,
		"prompt":        runPrompt,
		"sessions":      runSessions,
		"groups":        runGroups,
		"devoirs":       runDevoirs,
		"cdt":           runCDT,
		"cdt-docs":      runCDTDocs,
		"devoir":        runDevoir,
		"import-csv":    runImportCSV,
		"appreciations": runAppreciations,
		"appel":         runAppel,
		"emargement":    runEmargement,
		"ics":           runICS,
	}
	if args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		printUsage()
		return nil
	}
	if fn, ok := handlers[args[0]]; ok {
		return fn(args[1:])
	}
	return fmt.Errorf("commande inconnue %q (lancez 'netyapi --help' ou 'netyapi schema')", args[0])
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
	defer func() {
		if cerr := conn.Close(); cerr != nil {
			fmt.Fprintf(os.Stderr, "fermeture CDP: %v\n", cerr)
		}
	}()
	prog := tea.NewProgram(tui.NewModel(netypareo.NewClient(conn)), tea.WithAltScreen())
	_, err = prog.Run()
	return err
}

func runMCP(args []string) error {
	fs := flag.NewFlagSet("mcp", flag.ContinueOnError)
	cdpURL := fs.String("cdp", envOrDefault("NETYAPI_CDP_URL", defaultCDPURL), "URL Chrome CDP")
	if err := fs.Parse(args); err != nil {
		return err
	}
	client, cleanup, err := connectClient(*cdpURL)
	if err != nil {
		return err
	}
	defer cleanup()

	srv := mcp.NewServer("netyapi", appVersion)
	mcp.RegisterNetYpareoTools(srv, client)
	return srv.Serve(context.Background(), os.Stdin, os.Stdout)
}

func runSchema(_ []string) error {
	srv := mcp.NewServer("netyapi", appVersion)
	mcp.RegisterNetYpareoTools(srv, nil)
	spec := map[string]any{
		"name":        "netyapi",
		"version":     appVersion,
		"description": "LLM-friendly CLI, Charm TUI, and MCP server for NetYPareo teachers",
		"cli_commands": []string{
			"tui", "chrome", "mcp", "schema", "prompt [--target antigravity|claude|cursor|generic] [--json]",
			"sessions --json", "groups --json", "devoirs --json",
			"cdt --seance <id> [--get | --title <t> --content <c> [--cahier <id>]] [--json]",
			"cdt-docs --seance <id> [--cahier <id>] [--upload <file>|--delete <token>|--seq-list|--seq-copy <v1,v2>] [--json]",
			"devoir --group <id> --period <id> --subject <id> --theme <t> --date <JJ/MM/AAAA> [--json]",
			"import-csv [--dry-run] [--create-missing] [--json] <file.csv>",
			"appreciations --group <id> --period <id> --subject <id> [--set <field=text>] [--json]",
			"appel --seance <id> [--submit --absent <id1,id2> --motif <code>] [--json]",
			"emargement --seance <id> --action <absent|remove-absent|retard|remove-retard|sign|cancel> [--student <id>] [--json]",
			"ics [--from JJ-MM-AAAA] [--to JJ-MM-AAAA] [--out planning.ics] [--json]",
		},
		"mcp_tools": srv.Definitions(),
	}
	return writeJSON(os.Stdout, spec)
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
	fmt.Printf("Chrome lance (PID %d) sur port CDP %d. Connectez-vous puis lancez 'netyapi tui' ou 'netyapi mcp'.\n", cmd.Process.Pid, *port)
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

func writeJSON(w *os.File, payload any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(payload)
}

func printUsage() {
	fmt.Println("Usage: netyapi <tui|chrome|mcp|schema|prompt|sessions|groups|devoirs|cdt|cdt-docs|devoir|import-csv|appreciations|appel|emargement|ics> [options]")
	fmt.Println("Tip for LLM agents: run 'netyapi prompt' for an install prompt, 'netyapi schema' for JSON schemas, or 'netyapi mcp' over stdio.")
}
