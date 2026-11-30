# Mitwirken

## Sprache auswählen

| Русский | English | Español | 中文 | Français | Deutsch |
| --- | --- | --- | --- | --- | --- |
| [Русский](https://github.com/yaleksandr89/go-project-skeleton/blob/master/.github/CONTRIBUTING.md) | [English](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/en/CONTRIBUTING.md) | [Español](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/es/CONTRIBUTING.md) | [中文](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/zh/CONTRIBUTING.md) | [Français](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/fr/CONTRIBUTING.md) | **Deutsch** |

Melden Sie Fehler in [Issues](https://github.com/yaleksandr89/go-project-skeleton/issues); für Schwachstellen gilt die [Sicherheitsrichtlinie](https://github.com/yaleksandr89/go-project-skeleton/security/policy).

## Vor dem Öffnen eines PR

- Besprechen Sie wesentliche API-, Kompatibilitäts-, Abhängigkeits- und Sicherheitsänderungen vor der Umsetzung.
- Erstellen Sie einen Aufgaben-Branch und verwenden Sie signierte Conventional Commits mit russischen Beschreibungen.
- Prüfen Sie den vollständigen Diff, führen Sie die Prüfungen aus und nennen Sie tatsächliche Ergebnisse und Einschränkungen.
- Synchronisieren Sie alle sechs Sprachen; verwenden Sie nur synthetische Daten.
- Veröffentlichen Sie keine Geheimnisse oder Schwachstellendetails in öffentlichen Issues.

Befehle und Codeanforderungen stehen unter [Entwicklung](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/de/development.md).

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
