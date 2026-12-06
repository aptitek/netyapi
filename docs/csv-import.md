# Format d'import CSV multi-classes et multi-devoirs

`netyapi` permet d'importer en une seule passe les notes de plusieurs classes (groupes) et de plusieurs devoirs depuis un fichier CSV (séparateur `,` ou `;`, encodage UTF-8 avec ou sans BOM).

## Colonnes supportées

| Colonne | Obligatoire | Description |
| :--- | :--- | :--- |
| `classe` | Oui | Nom du groupe (`[BDX] MIA4 28.1`) ou `codeGroupe` numérique (`200001`) |
| `devoir` | Oui | Thème du devoir (`TP Docker`) ou `codeDevoir` numérique (`400001`) |
| `apprenant` | Oui (ou `code_apprenant`) | Nom complet (`NOM Prénom` ou `Prénom NOM`), insensible à la casse et aux accents |
| `code_apprenant` | Optionnel | Identifiant numérique NetYParéo (`data-code-apprenant`) pour correspondance exacte |
| `note` | Optionnel | Valeur numérique entre `0` et `20` (virgule ou point accepté, ex. `16,5` ou `16.5`) |
| `motif_absence` | Optionnel | Code motif NetYParéo (`59` = Absence justifiée, `60` = Absence injustifiée) |
| `matiere` | Requis si création auto | Nom ou `codeMatiere` pour créer automatiquement un devoir manquant |
| `type_evaluation` | Optionnel | Code type d'évaluation (défaut `4` = Devoir Maison) |
| `coefficient` | Optionnel | Coefficient du devoir (défaut `1`) |
| `date_devoir` | Optionnel | Date au format `JJ/MM/AAAA` (défaut : date du jour) |

## Exemple de fichier CSV

```csv
classe,devoir,matiere,date_devoir,coefficient,apprenant,code_apprenant,note,motif_absence
[BDX] MIA4 28.1,TP Docker,DOCKER ET KUBERNETES,06/12/2026,1,DUPONT Alice,600001,18.5,
[BDX] MIA4 28.1,TP Docker,DOCKER ET KUBERNETES,06/12/2026,1,MARTIN Lea,,15,
[BDX] MIA4 28.1,DST Kubernetes,DOCKER ET KUBERNETES,07/12/2026,2,DUPONT Alice,600001,,60
[LIL] MIA4 27.1,TP API Python,API EN PYTHON,06/12/2026,1,DUPONT Jean,,17.25,
```

## Comportement lors de l'import

1. **Validation locale préalable** : toutes les lignes sont validées (notes dans `[0, 20]`, format de date `JJ/MM/AAAA`, absence de doublons sur `(classe, devoir, apprenant)`) avant tout appel réseau.
2. **Regroupement par `(classe, devoir)`** : chaque lot correspond à un seul formulaire NetYParéo (`POST /evaluation/devoir/notes/modifier/`), limitant strictement le nombre de requêtes HTTP.
3. **Mode simulation (`--dry-run`)** : affiche le plan d'import détaillé sans écrire sur NetYParéo.
4. **Création automatique (`--create-missing`)** : crée les devoirs inexistants dans NetYParéo avant d'y injecter les notes.
