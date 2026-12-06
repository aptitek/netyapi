---
trigger: model_decision
description: Guidance for safely automating NetYParéo teacher tasks (cahier de textes, devoirs, and CSV grades import) using netyapi.
---

# NetYParéo Teacher Automation Rules

Follow these safety defaults whenever interacting with NetYParéo via `netyapi` MCP tools or CLI commands:

## Authentication and Session Hygiene

- **Never bypass Cloudflare or CAPTCHAs.** Ask the user to run `netyapi chrome` and sign in manually in the visible Chrome window (`127.0.0.1:9222`).
- **Verify the active session first** with `netypareo_list_groups` (or `netyapi groups --json`) before performing writes.

## Safe Write Defaults

- **Always dry-run CSV imports first.** Call `netypareo_import_csv_grades` with `dry_run: true` and present the matched/unmatched summary before asking the user to confirm live writing (`dry_run: false`).
- **Confirm target IDs** (`session_id`, `group_id`, `devoir_id`) before creating or updating a cahier de textes or devoir.
- **Keep requests minimal** and avoid unnecessary polling against the school portal.
