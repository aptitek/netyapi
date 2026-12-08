# Intégration MCP et usage LLM (`netyapi mcp` & `--json`)

`netyapi` est conçu nativement pour être piloté par des agents IA / LLM (Claude Desktop, Cursor, Antigravity, scripts d'automatisation) via un serveur **MCP (Model Context Protocol)** intégré sur `stdio`, ainsi que des commandes CLI déterministes avec sortie `--json`.

## Prérequis

1. Installer le binaire :

```bash
mise use -g github:aptitek/netyapi@0.2.1
```

2. Installer le plugin Antigravity (`.agents/plugins/netyapi/`) ou générer le prompt d'installation pour n'importe quel agent :

```bash
# Afficher le prompt prêt à coller dans votre agent :
netyapi prompt
```

3. Ouvrir Chrome avec profil dédié et se connecter à NetYParéo :

```bash
netyapi chrome
```

## Serveur MCP (`netyapi mcp`)

Ajoutez la configuration suivante dans votre client MCP (Claude Desktop, Cursor, VS Code / Antigravity) :

```json
{
  "mcpServers": {
    "netyapi": {
      "command": "netyapi",
      "args": ["mcp"],
      "env": {
        "NETYAPI_CDP_URL": "http://127.0.0.1:9222"
      }
    }
  }
}
```

### Outils MCP exposés

| Outil | Description |
| :--- | :--- |
| `netypareo_list_sessions` | Liste les séances du formateur sur une plage de dates (`from`, `to`, `limit`) |
| `netypareo_get_cahier` | Lit les cahiers de textes existants d'un `session_id` (`cahier_id`, `title`, `content_html`) |
| `netypareo_save_cahier_texte` | Crée ou met à jour un cahier de textes pour un `session_id` |
| `netypareo_list_groups` | Liste les classes/groupes et types d'évaluation du formateur |
| `netypareo_list_periods_subjects` | Liste les périodes ouvertes et matières d'un `group_id` |
| `netypareo_list_devoirs` | Liste les devoirs existants |
| `netypareo_create_devoir` | Crée un nouveau devoir pour un groupe, une période et une matière |
| `netypareo_get_devoir_notes` | Lit les apprenants et les notes actuelles d'un `devoir_id` |
| `netypareo_import_csv_grades` | Importe des notes multi-classes / multi-devoirs (`csv_path` ou `csv_content`, `dry_run` par défaut à `true`) |
| `netypareo_get_appreciations` | Lit les appréciations par matière d'un groupe et d'une période |
| `netypareo_save_appreciations` | Enregistre des appréciations par matière |
| `netypareo_get_appel` | Lit la feuille d'appel (présents/absents) d'une séance |
| `netypareo_submit_appel` | Valide l'appel d'une séance avec la liste des absents |
| `netypareo_emargement` | Pilote l'émargement dématérialisé (`absent`, `retard`, `sign`, `cancel`) |
| `netypareo_export_planning_ics` | Exporte le planning formateur au format iCalendar (`.ics` RFC 5545) |
| `netypareo_list_cahier_documents` | Liste les documents joints d'un cahier de textes (`session_id`, `cahier_id` optionnel) |
| `netypareo_upload_cahier_document` | Téléverse un fichier local (`<= 5 MiB`) dans un cahier de textes (`cahier_id` optionnel) |
| `netypareo_delete_cahier_document` | Supprime un document d'un cahier de textes via son `file_token` (`cahier_id` optionnel) |
| `netypareo_sequence_documents` | Liste ou recopie les documents de séquence liés à un cahier de textes (`cahier_id` optionnel) |

## Mode CLI structuré pour agents (`--json` & `schema`)

Un agent disposant d'un outil shell peut découvrir l'intégralité des capacités et schémas en un seul appel :

```bash
netyapi schema
```

Toutes les commandes supportent `--json` pour une sortie structurée exploitable sans parsing fragile :

```bash
netyapi sessions --json --limit 5
netyapi groups --json
netyapi devoirs --json
netyapi cdt --seance 300001 --title "Docker" --content "<p>Introduction</p>" --json
netyapi import-csv --dry-run --json notes.csv
```
