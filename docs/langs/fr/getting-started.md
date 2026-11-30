# Premiers pas

<!-- skeleton-only:start -->
## Créer un projet

> [!IMPORTANT]
> Conservez ce guide hors de la nouvelle copie ou ouvrez-le dans le dépôt source : l’initialisation modifie le guide local. Choisissez un scénario de création et un mode d’initialisation. Arrêtez-vous en cas d’erreur. Vérifiez le remote avant le push ; la branche principale de Git et GitHub doit correspondre à `--branch`. Les commandes Git et de nettoyage utilisent Bash (Git Bash sous Windows).

## Local-first

Local-first : téléchargez le [ZIP master](https://github.com/yaleksandr89/go-project-skeleton/archive/refs/heads/master.zip), puis extrayez-le dans `my-project`. N’utilisez pas Fork. Créez un historique indépendant ; ajouter les fichiers d’origine à l’index permet de comparer les changements.

```bash
cd my-project &&
git init -b master &&
git add -- .
```

## GitHub-first

GitHub-first : ouvrez [Use this template](https://github.com/yaleksandr89/go-project-skeleton/generate), choisissez Create a new repository, indiquez propriétaire, `my-project`, visibilité et désactivez Include all branches. Clonez le nouveau dépôt ; la copie doit être propre et la branche master.

```bash
git clone -o github git@github.com:example-owner/my-project.git &&
cd my-project &&
git status &&
git branch --show-current
```

```bash
git switch -c chore/initialize-project
```

## Initialisation

Exécutez depuis la racine de la nouvelle copie. Options obligatoires : `--repo` (nom du dépôt) et `--description` (description anglaise sur une ligne). Facultatives : `--owner` (`yaleksandr89` par défaut), `--display` (nom affiché), `--branch` (`master` par défaut). Le chemin du module est dérivé de owner/repo. Les noms utilisent un sous-ensemble sûr de GitHub et Go ; voir `--help`. L’initialiseur n’appelle ni Git, ni programmes externes, ni réseau.

### Prévisualisation et application

```bash
go run ./tools/initializer --help

go run ./tools/initializer \
  --owner=example-owner \
  --repo=my-project \
  --description="My Go project."

go run ./tools/initializer \
  --owner=example-owner \
  --repo=my-project \
  --description="My Go project." \
  --apply
```

Mode interactif à la place des options : écriture uniquement après `yes`.

```bash
go run ./tools/initializer
```

## Après initialisation

> [!WARNING]
> Après `Initialization applied.`, examinez le diff. Les identifiants ont été remplacés et les liens éventuels vers la couverture du modèle retirés des README. En cas d’écriture partielle, inspectez les fichiers modifiés signalés ; ne relancez pas sur un résultat partiel. Supprimez les fichiers seulement dans le projet dérivé. En cas de changement de propriétaire, vérifiez l’attribution de licence et le financement.

```bash
git diff --stat
git diff --check
git diff
```

### Suppression des fichiers propres au modèle

Local-first avec fichiers d’origine indexés et sans premier commit :

```bash
git rm --cached -- tools/initializer/main.go tools/initializer/initializer.go \
  tools/initializer/initializer_test.go tools/initialization-map.json &&
rm -- tools/initializer/main.go tools/initializer/initializer.go \
  tools/initializer/initializer_test.go tools/initialization-map.json &&
git rm --cached --ignore-unmatch -- docs/assets/go-project-skeleton-readme-cover.png &&
if [ -f docs/assets/go-project-skeleton-readme-cover.png ]; then
  rm -- docs/assets/go-project-skeleton-readme-cover.png
fi
```

GitHub-first avec commit initial existant :

```bash
git rm -- tools/initializer/main.go tools/initializer/initializer.go \
  tools/initializer/initializer_test.go tools/initialization-map.json &&
git rm --ignore-unmatch -- docs/assets/go-project-skeleton-readme-cover.png
```

Remplacez l’exemple par la logique métier et adaptez tests, métadonnées, documentation et couvertures au projet. Lancez les vérifications de Développement.

```bash
# Vérifier la version de Go
go version

# Lister les fichiers à formater
gofmt -l .

# Vérifier les modifications de module sans écrire
go mod tidy -diff

# Exécuter les tests
go test ./...

# Analyser le code
go vet ./...

# Compiler les paquets
go build ./...

# Vérifier les espaces superflus
git diff --check
```

`gofmt -l .` ne doit lister aucun fichier.

```bash
git add -u
git diff --cached --stat
git diff --cached --check
git diff --cached
```

## Premier commit et push

Local-first : créez un dépôt GitHub vide sans README, LICENSE ni .gitignore. Configurez General, Actions et Security avant le push ; connectez ensuite le remote vérifié.

```bash
git commit -S -m "feat: инициализировать Go-проект"
git remote add github git@github.com:example-owner/my-project.git
git remote -v
```

```bash
git push -u github master
```

GitHub-first : le remote existe ; envoyez la branche, ouvrez une PR vers master, attendez CI et fusionnez. Ne réécrivez pas le commit initial GitHub.

```bash
git commit -S -m "feat: инициализировать Go-проект"
git remote -v
```

```bash
git push -u github chore/initialize-project
```
<!-- skeleton-only:end -->

Clonez le dépôt ou ouvrez une copie locale existante. Installez Go, définissez l’objectif, le point d’entrée et la logique métier. Lancez les vérifications de [Développement](development.md).

## Paramètres GitHub et premier CI

GitHub Template Repository copie les fichiers, pas les réglages, Secrets ou Variables. Configurez General, Actions et Advanced Security avant le premier push ; ajoutez Rulesets après le premier CI réussi lorsque les noms des checks sont connus. Les réglages disponibles dépendent de la visibilité, du forfait et des droits.

Les paramètres conservent les libellés anglais de GitHub. Dans Actions choisissez le propriétaire réel ; pour les tags utilisez Add target → Include by pattern → `v*`.

### General

| Paramètre | Valeur |
| --- | --- |
| Issues | ON |
| Discussions | ON |
| Sponsorships | ON (si le financement est configuré) |
| Preserve this repository | ON |
| Enable release immutability | ON |
| Wikis | OFF |
| Projects | OFF |
| Allow merge commits | ON |
| Automatically delete head branches | ON |
| Allow squash merging | OFF |
| Allow rebase merging | OFF |
| Allow auto-merge | OFF |
| Template repository | ON (modèle uniquement), OFF (projet dérivé) |
| Topics | Selon le projet |
| Social preview | Selon le projet |

### Actions → General

| Paramètre | Valeur |
| --- | --- |
| Allow OWNER, and select non-OWNER, actions and reusable workflows | ON |
| Allow actions created by GitHub | OFF |
| Allow actions by Marketplace verified creators | OFF |
| Require actions to be pinned to a full-length commit SHA | ON |
| Check, workflow run, status, artifact and log retention | 90 days |
| Require approval for all external contributors | ON |
| Read repository contents and packages permissions | ON |
| Allow GitHub Actions to create and approve pull requests | OFF |

Allow or block specified actions and reusable workflows:

```text
actions/checkout@*,
actions/setup-go@*
```

### Rulesets

| Paramètre | Protect master | Protect release tags (si utilisés) |
| --- | --- | --- |
| Enforcement status | Active | Active |
| Bypass list | Vide | Vide |
| Target | Branche principale | `v*` |
| Restrict creations | OFF | OFF |
| Restrict updates | OFF | ON |
| Restrict deletions | ON | ON |
| Block force pushes | ON | ON |
| Require signed commits | ON | — |
| Require a pull request before merging | ON | — |
| Required approvals (un responsable) | 0 | — |
| Allowed merge methods | Merge | — |
| Require status checks to pass | Checks réussis réels | — |
| Require branches to be up to date before merging | ON | — |
| Require extra approval for unattributed changes | OFF | — |
| Require linear history | OFF | — |
| Require merge queue | OFF | — |
| Require review from Code Owners | OFF | — |

```text
ubuntu-latest / Go 1.26.x / Quality checks
ubuntu-latest / Go 1.27.x / Quality checks
windows-latest / Go 1.26.x / Quality checks
windows-latest / Go 1.27.x / Quality checks
```

### Advanced Security

| Paramètre | Valeur |
| --- | --- |
| Private vulnerability reporting | ON |
| Dependency graph | ON |
| Dependabot alerts | ON |
| Secret Protection | ON |
| Push protection | ON |
| Automatic dependency submission | Disabled |
| Dependabot security updates | OFF |
| Grouped security updates | OFF |
| Malware alerts | OFF |
| AI Scan for repositories | OFF |
| AI Scan for pull requests | OFF |
| Scan for AI applications | OFF |
| Copilot Autofix | OFF |
| Agentic autofix | OFF |
| CodeQL analysis | Non configuré |
| Dependabot version updates | Non configuré |
| Check runs failure threshold | High or higher / Only errors |

Utilisez Actions → CI → Run workflow pour lancer manuellement CI. Vérifiez CI sur PR et master. Quatre contrôles sont attendus : deux versions de Go et deux systèmes. N’exigez pas de checks inexistants. Ne créez ni tag ni release pour les projets smoke temporaires. Une vraie release exige une décision du propriétaire.
