# NetYParéo — Documentation de l'API Formateur (IPSSI / `ymag.cloud`)

Documentation technique des routes HTTP/AJAX de l'espace **Formateur** (`personnel`) sur NetYParéo (`https://ecole-ipssi.ymag.cloud/index.php`), relevées et validées en direct via Chrome DevTools Protocol (CDP).

## Vue d'ensemble et prérequis

- **Base URL** : `https://ecole-ipssi.ymag.cloud/index.php`
- **Nature de l'API** : application PHP rendue côté serveur + appels AJAX jQuery (`X-Requested-With: XMLHttpRequest`). Il n'existe pas d'API REST publique accessible avec un compte formateur.
- **Encodage** :
  - Pages et fragments HTML : `windows-1252` (à décoder explicitement avant parsing).
  - Réponses AJAX JSON : `UTF-8`.
- **Formulaires POST** : `application/x-www-form-urlencoded; charset=UTF-8`.
- **Slash final** : la majorité des routes exigent un `/` terminal (sinon le serveur retourne `404`).
- **Protection Cloudflare** : l'instance `ecole-ipssi.ymag.cloud` applique un *Cloudflare Managed Challenge* lié au `User-Agent` et à l'empreinte TLS du navigateur. L'authentification doit donc être réalisée par l'utilisateur dans une fenêtre Chrome visible, puis les appels authentifiés sont exécutés dans le contexte de l'onglet via CDP.
- **Découverte dynamique des routes** : chaque page injecte ses routes AJAX via `application.setRoutes([...])` dans un bloc script inline.

## Constantes métier (`application.constantes`)

| Constante | Valeur | Description |
| :--- | :--- | :--- |
| `CST_PERSONNEL` | `93500` | Ressource de type formateur / personnel |
| `CST_GROUPE` | `63000` | Ressource de type groupe / classe |
| `CST_GROUPE_COURT` | `63250` | Groupe formation courte |
| `CST_FORMATION` | `56500` | Ressource de type formation |
| `CST_APPRENANT` | `7500` | Ressource de type apprenant |
| `CST_MATIERE` | `81500` | Type matière / séance pédagogique |
| `CST_SEANCE` | `109000` | Type séance |
| `CST_INSCRIPTION` | `75000` | Type inscription |
| `CST_ENTREPRISE` | `41500` | Type entreprise |
| `CST_CSRF_INPUT_NAME` | `antiCSRFToken` | Nom du champ CSRF caché sur les formulaires d'écriture |

## Authentification et gestion de session

| Action | Méthode & Route | Détails |
| :--- | :--- | :--- |
| Page de connexion | `GET /` | Contient le formulaire `POST /authentication/` et le champ `token_csrf`. |
| Accueil formateur | `GET /personnel/accueil` | Expose `typeRessource = 93500`, `codeRessource = <codePersonnel>`, et les menus pédagogiques. |
| Maintien de session | `GET /rester-connecter/` | Renvoie `{"status":"success"}` et prolonge le cookie de session (`IPSSI75`). |
| Changement d'année | `GET /periode/modification/?code_session=<id>` | Bascule la session scolaire active (ex. `8` = `2026-2027`, `7` = `2025-2026`). |
| Déconnexion | `GET /logout/` | Invalide la session serveur. |

## Planning et séances formateur

### Jours contenant des séances

- **Route** : `GET /planning/datepicker/infos/93500/{codePersonnel}/{JJ-MM-AAAA debut}/{JJ-MM-AAAA fin}/1/1`
- **Réponse JSON** :

```json
{
  "typeRessource": 93500,
  "codeRessource": 100001,
  "dateDebut": "01/09/2026",
  "dateFin": "31/03/2027",
  "jours": ["23/09/2026", "04/01/2027"]
}
```

### Séances d'une journée

- **Route** : `GET /planning/jour/ajax/{JJ}/{MM}/{AAAA}`
- **Header** : `X-Requested-With: XMLHttpRequest`
- **Réponse JSON** : objet `planningJSON` contenant `semaines[].ressources[].seances[]` :

```json
{
  "code": 300001,
  "type": 81500,
  "libelle": "DOCKER ET KUBERNETES",
  "numJour": 1,
  "minuteDebut": 540,
  "duree": 240,
  "numSemaine": 202701,
  "detail": ["[LYN] MIA4 28.1, [BDX] MIA4 28.1"],
  "metadatas": {
    "codeMatiere": 4688,
    "coeff": 1,
    "codesGroupes": [200001, 200002]
  }
}
```

### Planning cahier de textes

- **Route** : `GET /pedagogie/cahier-textes/planning/`
- **Paramètres optionnels** : `semaineDebut=<AAAAWW>&ressources=<base64([{"code":<id>,"type":93500}])>&modeAffichage=0`
- Contient le sélecteur `select[name="codeGroupe"]` (liste des groupes du formateur) et la variable inline `var planningJSON = {...};`.

## Cahier de textes (lecture et écriture)

### Lire les cahiers existants d'une séance

- **Route** : `POST /planning/seance/cahier-de-textes/` (`X-Requested-With: XMLHttpRequest`)
- **Champs** : `codeSeance=<codeSeance>`, `typeRessource=93500`, `codeRessource=<codePersonnel>`.
- **Réponse HTML (`windows-1252`)** : fragment `#liste-cahier-texte-seance-{codeSeance}` listant chaque cahier existant dans un bloc `.js-net-cahier` :
  - Identifiant `code_net_cahier` : attribut `data-net-cahier="<id>"` et lien `/index.php/pedagogie/cahier-de-textes/saisir/{codeSeance}/{codeNetCahier}/`.
  - Titre : `.category-header-title`.
  - Contenu HTML : `.formated-text`.

### Formulaire de saisie d'une séance

- **Route** : `GET /pedagogie/cahier-de-textes/saisir/{codeSeance}/{codeNetCahier?}`
- Renvoie la page HTML contenant le formulaire `#saisie-cdt` (action `/index.php/pedagogie/cahier-de-textes/ajouter/`).

### Création ou mise à jour d'un cahier de textes

- **Route** : `POST /pedagogie/cahier-de-textes/ajouter/`
- **Content-Type** : `application/x-www-form-urlencoded; charset=UTF-8`
- **Champs** :

| Champ | Valeur | Description |
| :--- | :--- | :--- |
| `code_net_cahier` | `"null"` ou `<id>` | `"null"` pour créer, ou l'identifiant existant pour mettre à jour |
| `code_seance` | `<codeSeance>` | Identifiant de la séance issu du planning |
| `is_cahier_groupe` | `"1"` | Cahier commun aux groupes de la séance |
| `nom_net_cahier` | `<titre>` | Titre de la séance dans le cahier de textes |
| `memo_net_cahier` | `<html_ou_texte>` | Contenu pédagogique (HTML simple accepté) |

- **Réponse JSON (`HTTP 200`)** :

```json
{
  "code_net_cahier": 500001
}
```

### Routes associées (cahier de textes & travail à faire)

- `GET /pedagogie/cahier-de-textes/bilan/liste-periodes/` : bilan par période.
- `GET /pedagogie/cahier-de-textes/synthese/saisies/` : synthèse des saisies.
- `GET /pedagogie/travail-a-faire/liste-suivi/` : suivi du travail à faire.
- `GET /pedagogie/travail-a-faire/saisie/{codeNetCahier?}/{codeNetTravailAFaire?}` : modale de saisie d'un travail à faire.

## Groupes, devoirs et saisie des notes

### Groupes et types d'évaluation

- **Route** : `GET /evaluation/devoir/editer/`
- Contient :
  - `input[name="antiCSRFToken"]` : jeton CSRF requis pour `POST /evaluation/devoir/modifier/`.
  - `select[name="codeTypeEvaluation"]` : liste des types d'évaluation (`4` = `DEVOIR MAISON`, `3` = `DST`, `19` = `EXAMEN ECRIT`, etc.).
  - `var groupesFI = [...]` : tableau JSON des groupes accessibles (`codeGroupe`, `nomGroupe`, `abregeGroupe`, `etenduGroupe`, `codeFormation`, `nbApprenant`).

### Périodes d'évaluation d'un groupe

- **Route** : `GET /evaluation/devoir/periode-ressource/lister/63000/{codeGroupe}`
- **Réponse JSON** :

```json
{
  "PERIODES_DISPONIBLES": [
    {
      "codePeriodeEvaluation": 25,
      "dateDeb": "01/09/2026",
      "dateFin": "01/10/2027",
      "nomPeriodeEvaluation": "Annuelle"
    }
  ],
  "PERIODES_VERROUILLEES": [],
  "PERIODES_INVALIDES": []
}
```

> Choisir une période présente dans `PERIODES_DISPONIBLES` et **absente** de `PERIODES_INVALIDES` / `PERIODES_VERROUILLEES`.

### Matières d'un groupe pour une période

- **Route** : `GET /evaluation/devoir/matiere-avec-referentiel/lister/63000/{codeGroupe}/{codePeriodeEvaluation}`
- **Réponse JSON** :

```json
[
  {
    "codeMatiere": 4687,
    "nomNetMatiere": "API EN PYTHON / PYTHON - DJANGO RESTFUL WEB SERVICES POUR DE L'I.A"
  }
]
```

### Création ou modification d'un devoir

- **Route** : `POST /evaluation/devoir/modifier/`
- **Content-Type** : `application/x-www-form-urlencoded; charset=UTF-8`
- **Champs** :

| Champ | Exemple | Description |
| :--- | :--- | :--- |
| `antiCSRFToken` | `<token_64_hex>` | Extrait de `GET /evaluation/devoir/editer/` |
| `codeRessource` | `200001` | Identifiant du groupe (`codeGroupe`) |
| `typeRessource` | `63000` | `CST_GROUPE` |
| `codeDevoir` | `""` ou `<id>` | Vide pour une création |
| `codeTypeEvaluation` | `4` | Identifiant du type d'évaluation |
| `coefficient` | `1` | Coefficient numérique |
| `codeGroupe` | `200001` | Identifiant du groupe |
| `codeFormation` | `""` | Vide lorsque le devoir cible un groupe |
| `codePeriodeEvaluation` | `25` | Période valide du groupe |
| `codeMatiere` | `4687` | Matière valide pour la période |
| `dateDevoir` | `06/12/2026` | Format strict `JJ/MM/AAAA` |
| `datePublication` | `06/12/2026` | Format strict `JJ/MM/AAAA` |
| `themeDevoir` | `TP Docker` | Intitulé du devoir |
| `redirectTo` | `@editerNotesDevoir` | Redirige directement vers `/evaluation/devoir/notes/editer/{codeDevoir}/` |

- **Réponse en cas de succès** : redirection `302` vers `/index.php/evaluation/devoir/notes/editer/{codeDevoir}/` (permet de récupérer immédiatement le `codeDevoir` créé).

### Liste et suppression des devoirs

- **Liste** : `GET /evaluation/devoir/lister/` (ou `POST` avec `filtreGroupe[]`, `filtreMatiere[]`, `filtreDateDeb`, `filtreDateFin`).
- **Suppression** : `GET /evaluation/devoir/supprimer/{codeDevoir}` (`@supprimerDevoir`).
- **Exports** : `GET /evaluation/devoir/pdf/{codeDevoir}/` et `GET /evaluation/devoir/exporter/{codeDevoir}/`.

### Saisie des notes d'un devoir

- **Ouverture** : `GET /evaluation/devoir/prepare-notes/{codeDevoir}/%40editerNotesDevoir/` (redirige vers `/evaluation/devoir/notes/editer/{codeDevoir}/`).
- **Structure HTML** (`#formulaireNotes`) :
  - Chaque apprenant correspond à une ligne `.table-polymorph-row-inner` contenant :
    - `a.js-btn-apprenant[data-code-apprenant]` : identifiant et nom complet (`NOM Prénom`).
    - `input.input-note[name="valeurNotes[<codeNote>]"]` : note décimale (`0` à `20`, séparateur `.`).
    - `select[name="codeMotifAbsences[<codeNote>]"]` : motif d'absence optionnel (`""`, `59`, `60`, etc.).
- **Enregistrement** : `POST /evaluation/devoir/notes/modifier/`
  - `antiCSRFToken` : jeton extrait du formulaire `#formulaireNotes`.
  - `codeDevoir` : identifiant du devoir.
  - `redirectTo` : `""`.
  - `valeurNotes[{codeNote}]` : note (ex. `"16.50"`) ou `""` si absent / non noté.
  - `codeMotifAbsences[{codeNote}]` : code motif ou `""`.

## Appréciations par matière

- **Page principale** : `GET /evaluation/appreciations-matiere/`
- **Chargement du tableau** (`@tableauAppreciationsMatiere`) : `POST /evaluation/appreciations-matiere/tableau/` avec `codeRessource` (`codeGroupe`), `typeRessource=63000`, `codePeriodeEvaluation`, `codeMatiere`.
- **Enregistrement** (`@saveAppreciationsMatiere`) : `POST /evaluation/appreciations-matiere/save/` avec `antiCSRFToken`, les paramètres de contexte et les champs `textarea` retournés par le tableau.

## Appel et émargement dématérialisé

### Appel sur une séance

- **Lecture** : `GET /appel/saisir/planning/{codeSeance}/`
  - Contient `#form-saisie-appel`, `antiCSRFToken` et les lignes `.table-polymorph-row-inner` portant `data-code-apprenant`, `data-nom-apprenant` et `data-button-appel-is-absent`.
- **Validation** : `POST /appel/valider/planning/` avec `antiCSRFToken`, `codeRessource` (`codePersonnel`), `typeRessource=93500`, `codeSeance`, `absents[]` et `codeMotif[<codeApprenant>]` (`60` = Absence injustifiée, `59` = Absence justifiée, `62` = Retard injustifié).

### Émargement dématérialisé

- **Ouverture de la feuille** : `GET /emargement/{codeSeance}` (attention : verrouille la session en mode émargement jusqu'à validation ou appel de `/emargement/annuler/`).
- **Actions AJAX** :
  - `POST /emargement/absence/` et `POST /emargement/supprimer-absence/`
  - `POST /emargement/retard-depart/` et `POST /emargement/supprimer-retard/`
  - `POST /emargement/enregistrer-emargement/` (signature formateur)
  - `POST /emargement/annuler/` (sortie du mode émargement)
  - `GET /emargement/pdf/{codeSeance}` (feuille de présence PDF)

## Export planning vers iCalendar (`.ics`)

`netyapi` génère un fichier **RFC 5545** (`.ics`, fuseau `Europe/Paris`) à partir des séances récupérées via `/planning/datepicker/infos/...` et `/planning/jour/ajax/...` (`netyapi ics --out planning.ics` ou outil MCP `netypareo_export_planning_ics`).

## Documents de séquence dans le cahier de textes

Un cahier de textes enregistré (`code_net_cahier`) dispose d'un espace GED dédié (`FileSystemContextCdtListeDocs`, répertoire `88330` « progression séance ») ainsi que d'une modale de recopie des documents de séquence.

### Contexte de signature (`fsParams`)

- **Route** : `GET /pedagogie/cahier-de-textes/saisir/{codeSeance}/{codeNetCahier}/`
- Extrait la variable inline `currentFsParams` (signature bcrypt régénérée à chaque requête).

### Lister les documents d'un cahier de textes

- **Route** : `POST /document/liste/1/` (`X-Requested-With: XMLHttpRequest`)
- **Champs** : `explorerId=cdt-document-{codeNetCahier}`, `fsParams={currentFsParams}`, `path=`, `showFileMenu=1`.
- Renvoie le tableau HTML des fichiers joints (liens `/document/telecharger/?fsParams=...&file={fileToken}`) ainsi que `directoryPath` (`"88330"`) et un `fsParams` rafraîchi.

### Téléverser ou supprimer un document

- **Téléversement** : `POST /document/televerser/` (`multipart/form-data`, `X-Requested-With: XMLHttpRequest`, taille max `5 MiB`) avec `fsParams`, `path` (`88330`) et `file`.
  - Réponse JSON : `{"status":"success","errors":[],"filesMetadata":[{"fileResourceId":...,"name":"...","mimeType":"..."}]}`.
- **Suppression** : `GET /document/supprimer/?fsParams={fsParams}&file={fileToken}` (`X-Requested-With: XMLHttpRequest`, avec un couple `fsParams` + `fileToken` issu du même appel `/document/liste/1/`).

### Recopier des documents de séquence

- **Modale** (`@modaleDocumentsSequence`) : `GET /pedagogie/cahier-de-textes/modale-docs-sequence/{codeNetCahier}/?fsParams={fsParams}` (`X-Requested-With: XMLHttpRequest`).
- Liste les cases à cocher `.js-chkbx-docs` des séquences abordées ; la soumission du formulaire en AJAX recopie les documents sélectionnés dans le cahier de textes.
- **Contrainte portail formateur** : les séquences pédagogiques sont gérées côté référentiel / administration YParéo ; le portail formateur n'expose aucune route permettant de téléverser directement un fichier dans une séquence. Les deux surfaces de téléversement accessibles au formateur sont la GED du cahier de textes (`POST /document/televerser/`, répertoire `88330`) et les **Documents de liaison** (`/pedagogie/documents-liaison/deposer/`).
