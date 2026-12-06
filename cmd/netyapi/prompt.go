package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func runPrompt(args []string) error {
	fs := flag.NewFlagSet("prompt", flag.ContinueOnError)
	target := fs.String("target", "antigravity", "Agent cible (antigravity, claude, cursor, generic)")
	asJSON := fs.Bool("json", false, "Sortie JSON structuree")
	if err := fs.Parse(args); err != nil {
		return err
	}
	text := buildInstallPrompt(*target)
	if *asJSON {
		return writeJSON(os.Stdout, map[string]string{
			"target":  strings.ToLower(strings.TrimSpace(*target)),
			"version": appVersion,
			"prompt":  text,
		})
	}
	fmt.Println(text)
	return nil
}

func buildInstallPrompt(target string) string {
	t := strings.ToLower(strings.TrimSpace(target))
	pluginStep := "Configure the MCP server in your agent settings with command `netyapi` and args `[\"mcp\"]`."
	if t == "antigravity" || t == "" {
		pluginStep = strings.Join([]string{
			"Install the Antigravity plugin from https://github.com/aptitek/netyapi (.agents/plugins/netyapi):",
			"  - Clone the repo and copy `.agents/plugins/netyapi` into `~/.gemini/config/plugins/netyapi` (or run `agy plugin install` on that directory).",
			"  - This bundles the `netyapi` MCP server (`mcp_config.json`), the `netyapi` skill (`skills/netyapi/SKILL.md`), and the NetYPareo safety rule (`rules/netypareo.md`).",
		}, "\n")
	}

	return fmt.Sprintf(`Install and configure netyapi (v%s) so you can help me manage NetYPareo (cahier de textes, devoirs, and multi-class CSV grades):

1. Install the standalone binary with mise:
   mise use -g github:aptitek/netyapi@%s
   Verify with: netyapi --help && netyapi schema

2. %s

3. Authentication workflow (never bypass Cloudflare):
   - When I need to interact with NetYPareo, ask me to run: netyapi chrome
   - I will sign in manually in the visible Chrome window (CDP on http://127.0.0.1:9222).
   - Once I confirm I am logged in, verify access with the MCP tool netypareo_list_groups (or CLI: netyapi groups --json).

4. Safety defaults:
   - Always run netypareo_import_csv_grades with dry_run=true first and show me the summary before writing grades.
   - Confirm session_id / group_id / devoir_id before any write operation.`, appVersion, appVersion, pluginStep)
}
