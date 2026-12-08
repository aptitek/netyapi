# NetYapi

Assistant formateur pour **NetYParéo** (`ymag.cloud`) écrit en **Go** : interface terminale **Charm** (`bubbletea` + `lipgloss`), import **CSV multi-classes / multi-devoirs**, serveur **MCP** natif (`stdio`), CLI `--json` orienté agents et **plugin Antigravity** prêt à l'emploi.

## Fonctionnalités

- **TUI Charm interactif** (`netyapi tui`) : navigation par onglets pour consulter vos séances, remplir le cahier de textes, créer des devoirs et importer des notes CSV.
- **Import CSV multi-classes & multi-devoirs** (`netyapi import-csv`) : détection automatique `,`/`;`, gestion des accents et noms inversés, mode simulation (`--dry-run`) et création automatique des devoirs manquants (`--create-missing`).
- **Documents de séquence & cahier de textes** (`netyapi cdt-docs`) : lister, téléverser (`<= 5 MiB`), supprimer des documents joints et recopier les documents de séquence.
- **Appréciations, Appels, Émargement & Export `.ics`** : `netyapi appreciations`, `netyapi appel`, `netyapi emargement`, `netyapi ics --out planning.ics`.
- **Connexion propre via Chrome CDP** (`netyapi chrome`) : l'authentification (et Cloudflare / 2FA éventuel) se fait normalement dans votre navigateur visible, sans aucun contournement anti-bot.
- **Serveur MCP & CLI LLM-friendly** : `netyapi mcp` (18 outils JSON-RPC 2.0 sur `stdio`), `netyapi schema`, `netyapi prompt`, et flag `--json` sur toutes les commandes.
- **Plugin Antigravity natif** (`.agents/plugins/netyapi/`) : manifeste `plugin.json`, `mcp_config.json`, skill `skills/netyapi/SKILL.md` et règle `rules/netypareo.md`.

## Installation rapide

### Via `mise` (recommandé)

```bash
mise use -g github:aptitek/netyapi@0.4.0
```

### Plugin Antigravity

Le plugin est livré dans `.agents/plugins/netyapi/` (auto-découvert dans le dépôt, ou installable globalement dans `~/.gemini/config/plugins/netyapi`) :

```bash
git clone https://github.com/aptitek/netyapi /tmp/netyapi && cp -r /tmp/netyapi/.agents/plugins/netyapi ~/.gemini/config/plugins/netyapi
```

Ou générez directement le prompt d'installation prêt à coller dans votre agent IA :

```bash
netyapi prompt
```

## Démarrage rapide

1. Lancez Chrome avec le profil dédié et connectez-vous à votre espace formateur NetYParéo :

```bash
netyapi chrome
```

2. Utilisez le TUI Charm ou les commandes CLI :

```bash
# Interface terminale interactive
netyapi tui

# Lister vos séances / classes / devoirs en JSON
netyapi sessions --json --limit 5
netyapi groups --json
netyapi devoirs --json

# Remplir un cahier de textes
netyapi cdt --seance 300001 --title "Docker & Kubernetes" --content "<p>Introduction aux conteneurs</p>"

# Simuler puis importer un CSV multi-classes et multi-devoirs
netyapi import-csv --dry-run notes.csv
netyapi import-csv --create-missing notes.csv
```

## Configuration MCP (Claude Desktop / Cursor / Antigravity)

```json
{
  "mcpServers": {
    "netyapi": {
      "command": "netyapi",
      "args": ["mcp"]
    }
  }
}
```

## Documentation

- [Documentation de l'API NetYParéo Formateur](./docs/netypareo-api.md)
- [Format d'import CSV multi-classes & multi-devoirs](./docs/csv-import.md)
- [Intégration MCP, plugin Antigravity & usage LLM](./docs/mcp-and-llm.md)
- [Architecture du projet](./docs/architecture.md)

## Développement & vérifications

```bash
mise run check
```

Exécute `go vet`, `go test -race`, `go build -o bin/netyapi`, `gitleaks detect` et `garde check --no-cache`.
