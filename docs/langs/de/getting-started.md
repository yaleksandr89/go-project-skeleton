# Erste Schritte

<!-- skeleton-only:start -->
## Projekt erstellen

> [!IMPORTANT]
> Bewahren Sie diese Anleitung außerhalb der neuen Kopie auf oder öffnen Sie sie im Quellrepository: die Initialisierung ändert die lokale Anleitung. Wählen Sie ein Erstellungsszenario und einen Initialisierungsmodus. Stoppen Sie bei Fehlern. Prüfen Sie das Remote vor dem Push; der Standardbranch in Git und GitHub muss zu `--branch` passen. Git- und Bereinigungsbefehle verwenden Bash (Git Bash unter Windows).

## Local-first

Local-first: Laden Sie das [ZIP von master](https://github.com/yaleksandr89/go-project-skeleton/archive/refs/heads/master.zip) herunter und entpacken Sie es nach `my-project`. Verwenden Sie keinen Fork. Beginnen Sie eine unabhängige Historie; mit den Originaldateien im Index lassen sich Änderungen vergleichen.

```bash
cd my-project &&
git init -b master &&
git add -- .
```

## GitHub-first

GitHub-first: Öffnen Sie [Use this template](https://github.com/yaleksandr89/go-project-skeleton/generate), wählen Sie Create a new repository, Besitzer, `my-project` und Sichtbarkeit; deaktivieren Sie Include all branches. Klonen Sie das neue Repository; der Arbeitsbaum muss sauber sein und der Branch master.

```bash
git clone -o github git@github.com:example-owner/my-project.git &&
cd my-project &&
git status &&
git branch --show-current
```

```bash
git switch -c chore/initialize-project
```

## Initialisierung

Führen Sie die Befehle im Stamm der neuen Kopie aus. Pflichtoptionen: `--repo` (Repositoryname) und `--description` (einzeilige englische Beschreibung). Optional: `--owner` (Standard `yaleksandr89`), `--display` (Anzeigename), `--branch` (Standard `master`). Der Modulpfad wird aus owner/repo abgeleitet. Namen verwenden eine sichere Teilmenge von GitHub- und Go-Namen; Details unter `--help`. Der Initializer ruft weder Git noch externe Programme oder das Netzwerk auf.

### Vorschau und Anwendung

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

Alternativ interaktiver Modus: Schreibvorgänge erfolgen erst nach `yes`.

```bash
go run ./tools/initializer
```

## Nach der Initialisierung

> [!WARNING]
> Prüfen Sie nach `Initialization applied.` den Diff. Bezeichner wurden ersetzt und eventuelle Verweise auf das Vorlagen-Cover aus den README entfernt. Prüfen Sie bei einem teilweisen Schreibfehler die gemeldeten geänderten Dateien; wiederholen Sie die Initialisierung nicht über ein Teilergebnis. Entfernen Sie Dateien nur im abgeleiteten Projekt. Prüfen Sie bei Besitzerwechsel Lizenzzuordnung und Finanzierung.

```bash
git diff --stat
git diff --check
git diff
```

### Vorlagendateien entfernen

Local-first mit Originaldateien im Index und ohne ersten Commit:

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

GitHub-first mit bestehendem Initialcommit:

```bash
git rm -- tools/initializer/main.go tools/initializer/initializer.go \
  tools/initializer/initializer_test.go tools/initialization-map.json &&
git rm --ignore-unmatch -- docs/assets/go-project-skeleton-readme-cover.png
```

Ersetzen Sie das Beispiel durch Fachlogik und passen Sie Tests, Metadaten, Dokumentation und Cover an. Führen Sie die Prüfungen unter Entwicklung aus.

```bash
# Go-Version prüfen
go version

# Dateien mit Formatierungsbedarf auflisten
gofmt -l .

# Moduländerungen ohne Schreibzugriff prüfen
go mod tidy -diff

# Tests ausführen
go test ./...

# Code analysieren
go vet ./...

# Pakete bauen
go build ./...

# Leerzeichenfehler prüfen
git diff --check
```

`gofmt -l .` darf keine Dateien ausgeben.

```bash
git add -u
git diff --cached --stat
git diff --cached --check
git diff --cached
```

## Erster Commit und Push

Local-first: Erstellen Sie ein leeres GitHub-Repository ohne README, LICENSE oder .gitignore. Konfigurieren Sie General, Actions und Security vor dem Push; verbinden Sie danach das geprüfte Remote.

```bash
git commit -S -m "feat: инициализировать Go-проект"
git remote add github git@github.com:example-owner/my-project.git
git remote -v
```

```bash
git push -u github master
```

GitHub-first: Das Remote besteht bereits; pushen Sie den Branch, öffnen Sie einen PR nach master, warten Sie CI ab und mergen Sie. Schreiben Sie den GitHub-Initialcommit nicht um.

```bash
git commit -S -m "feat: инициализировать Go-проект"
git remote -v
```

```bash
git push -u github chore/initialize-project
```
<!-- skeleton-only:end -->

Klonen Sie das Repository oder öffnen Sie eine bestehende lokale Kopie. Installieren Sie Go, bestimmen Sie Zweck, Einstiegspunkt und Fachlogik. Führen Sie die Prüfungen unter [Entwicklung](development.md) aus.

## GitHub-Einstellungen und erster CI-Lauf

GitHub Template Repository kopiert Dateien, keine Einstellungen, Secrets oder Variables. Konfigurieren Sie General, Actions und Advanced Security vor dem ersten Push; fügen Sie Rulesets nach dem ersten erfolgreichen CI hinzu, wenn die Check-Namen feststehen. Verfügbarkeit hängt von Sichtbarkeit, Tarif und Rechten ab.

Die Einstellungen verwenden englische GitHub-UI-Bezeichnungen. Wählen Sie in Actions den tatsächlichen Besitzer; für Tags nutzen Sie Add target → Include by pattern → `v*`.

### General

| Einstellung | Wert |
| --- | --- |
| Issues | ON |
| Discussions | ON |
| Sponsorships | ON (bei konfigurierter Finanzierung) |
| Preserve this repository | ON |
| Enable release immutability | ON |
| Wikis | OFF |
| Projects | OFF |
| Allow merge commits | ON |
| Automatically delete head branches | ON |
| Allow squash merging | OFF |
| Allow rebase merging | OFF |
| Allow auto-merge | OFF |
| Template repository | ON (nur Vorlage), OFF (abgeleitetes Projekt) |
| Topics | Projektspezifisch |
| Social preview | Projektspezifisch |

### Actions → General

| Einstellung | Wert |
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

| Einstellung | Protect master | Protect release tags (falls verwendet) |
| --- | --- | --- |
| Enforcement status | Active | Active |
| Bypass list | Leer | Leer |
| Target | Standardbranch | `v*` |
| Restrict creations | OFF | OFF |
| Restrict updates | OFF | ON |
| Restrict deletions | ON | ON |
| Block force pushes | ON | ON |
| Require signed commits | ON | — |
| Require a pull request before merging | ON | — |
| Required approvals (ein Maintainer) | 0 | — |
| Allowed merge methods | Merge | — |
| Require status checks to pass | Tatsächlich erfolgreiche Checks | — |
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

| Einstellung | Wert |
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
| CodeQL analysis | Nicht konfiguriert |
| Dependabot version updates | Nicht konfiguriert |
| Check runs failure threshold | High or higher / Only errors |

Starten Sie CI manuell über Actions → CI → Run workflow. Prüfen Sie PR- und master-CI. Erwartet werden vier Qualitätsprüfungen: zwei Go-Versionen auf zwei Betriebssystemen. Verlangen Sie keine fehlenden Checks. Erstellen Sie keine Tags oder Releases für temporäre Smoke-Projekte. Ein echter Release erfordert eine Entscheidung des Besitzers.
