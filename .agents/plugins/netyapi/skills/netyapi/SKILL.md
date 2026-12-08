---
name: netyapi
description: Manage NetYParéo teacher workflows (sessions, cahier de textes, devoirs, and multi-class CSV grades import) via netyapi MCP tools or --json CLI commands.
---

# NetYapi — NetYParéo Teacher Assistant

Use this skill when the user wants to inspect their NetYParéo teaching schedule, fill out a *cahier de textes*, create a *devoir*, read student grades, or import multi-class / multi-devoir CSV grades.

## Prerequisites

1. Ensure `netyapi` is installed (`mise use -g github:aptitek/netyapi@0.2.1`).
2. Ensure the user has signed in manually via `netyapi chrome` (CDP listening on `http://127.0.0.1:9222`).

## Standard Workflows

### Fill a Cahier de textes

1. Call `netypareo_list_sessions` (or `netyapi sessions --json`) to retrieve `session_id` (`codeSeance`) and check `hasCahier`.
2. Confirm the target session, title, and content with the user.
3. Call `netypareo_save_cahier_texte` with `session_id`, `title`, and `content`.

### Create a Devoir

1. Call `netypareo_list_groups` to get `group_id` and `eval_type_id`.
2. Call `netypareo_list_periods_subjects` for that `group_id` to get an open `period_id` and `subject_id`.
3. Call `netypareo_create_devoir` with `date` in `JJ/MM/AAAA` format.

### Multi-Class / Multi-Devoir CSV Grades Import

1. Run `netypareo_import_csv_grades` with `dry_run: true` first (passing `csv_path` or `csv_content`).
2. Review matched counts and any unmatched student names with the user.
3. Once approved, re-run with `dry_run: false` (and `create_missing: true` if new devoirs should be created automatically).

### Appreciations, Appel, Emargement, and ICS Export

- **Appreciations**: Call `netypareo_get_appreciations` then `netypareo_save_appreciations` (or `netyapi appreciations --group <id> --period <id> --subject <id> --json`).
- **Appel (roll call)**: Call `netypareo_get_appel` to inspect enrolled students, then `netypareo_submit_appel` after confirmation.
- **Emargement**: Use `netypareo_emargement` (`absent`, `remove-absent`, `retard`, `remove-retard`, `sign`, `cancel`).
- **Planning to `.ics`**: Call `netypareo_export_planning_ics` (or `netyapi ics --out planning.ics`).

### Cahier de textes Documents & Sequence Documents

- **Read existing cahiers (`code_net_cahier`)**: `netypareo_get_cahier` (or `netyapi cdt --seance <id> --get --json`).
- **List attached documents**: `netypareo_list_cahier_documents` (or `netyapi cdt-docs --seance <id> [--cahier <id>] --json`). When `--cahier` / `cahier_id` is omitted, it is auto-resolved from `session_id` if unique.
- **Upload a local file (`<= 5 MiB`)**: `netypareo_upload_cahier_document` (or `netyapi cdt-docs --seance <id> [--cahier <id>] --upload file.pdf --json`).
- **Delete an attached document**: `netypareo_delete_cahier_document` with `file_token`.
- **List or copy sequence documents**: `netypareo_sequence_documents` (or `netyapi cdt-docs --seance <id> [--cahier <id>] --seq-list` / `--seq-copy <v1,v2>`). Note: NetYParéo's teacher portal does not allow uploading files directly into pedagogical sequences; upload directly to the cahier de textes instead.
