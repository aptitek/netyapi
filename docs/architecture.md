# Architecture de `netyapi`

`netyapi` est un outil en ligne de commande et interface terminale (TUI) écrit en **Go** afin de produire un binaire statique unique, simple à installer, combinant **Charm** (`bubbletea`, `bubbles`, `lipgloss`) et une passerelle **Chrome DevTools Protocol (CDP)**.

## Principes d'architecture

Le projet suit le modèle **Functional Core, Imperative Shell** :

- **`internal/domain`** : types métier purs (séances, cahiers de textes, groupes, devoirs, notes, plan d'import CSV) et règles de validation déterministes sans effet de bord.
- **`internal/csvimport`** : parseur CSV pur (détection `,`/`;`, normalisation des noms d'apprenants sans accents, validation des notes `[0, 20]`, regroupement multi-classes et multi-devoirs).
- **`internal/netypareo`** : parseurs HTML/JSON purs pour les réponses NetYParéo (`planningJSON`, `groupesFI`, `#formulaireNotes`, `antiCSRFToken`) + client haut niveau s'appuyant sur une interface de transport injectable.
- **`internal/cdp`** : adaptateur impératif parlant au Chrome visible de l'utilisateur via WebSocket CDP (`127.0.0.1:9222`), exécutant les requêtes `fetch()` dans le contexte de session authentifié par l'utilisateur (sans aucun contournement Cloudflare).
- **`internal/tui`** : interface interactive Charm Bubble Tea (navigation par onglets : Séances & Cahier de textes, Devoirs & Notes, Import CSV multi-classes).
- **`cmd/netyapi`** : point d'entrée CLI (`tui`, `import-csv`, `cdt`, `devoir`, `chrome`).

## Flux d'authentification propre

1. L'utilisateur lance Chrome avec un profil dédié (`netyapi chrome` ou la commande affichée) et s'authentifie normalement sur NetYParéo.
2. `netyapi` s'attache à l'onglet NetYParéo ouvert sur `127.0.0.1:9222`.
3. Toutes les opérations lecture/écriture s'exécutent dans le contexte authentifié de l'onglet, avec décodage `windows-1252` / `UTF-8` automatique.
