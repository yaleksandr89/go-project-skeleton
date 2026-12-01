# Go Project Skeleton

[![Source](https://img.shields.io/badge/source-GitHub-blue?style=flat-square)](https://github.com/yaleksandr89/go-project-skeleton)
[![Go](https://img.shields.io/badge/Go-1.26%20%7C%201.27-00ADD8?style=flat-square)](https://go.dev/)
[![CI](https://github.com/yaleksandr89/go-project-skeleton/actions/workflows/ci.yml/badge.svg)](https://github.com/yaleksandr89/go-project-skeleton/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-MIT-brightgreen?style=flat-square)](../../../LICENSE)

![Titelseite der Go-Projektvorlage](../../assets/go-project-skeleton-readme-cover.png)

## Sprache auswählen

| Русский | English | Español | 中文 | Français | Deutsch |
| --- | --- | --- | --- | --- | --- |
| [Русский](../../../README.md) | [English](../en/README.md) | [Español](../es/README.md) | [中文](../zh/README.md) | [Français](../fr/README.md) | **Deutsch** |

Startcode für ein eigenständiges Go-Projekt mit Go Modules, Tests, Formatprüfung und GitHub Actions. Der Projekttyp (HTTP, CLI oder ein anderer) wird bei der Entwicklung gewählt; ein Anwendungseinstiegspunkt ist nicht vorgegeben.

## Voraussetzungen

- Go 1.26 oder 1.27; verwenden Sie für die Entwicklung den neuesten stabilen Patch von Go 1.27.
- Git für die Arbeit mit dem Repository.
- Das Startprojekt hat keine externen Module; eine separate Installation von Abhängigkeiten ist nicht nötig.

## Schnellstart

<!-- skeleton-only:start -->
Neues Projekt aus der Vorlage erstellen? Folgen Sie der [Schritt-für-Schritt-Anleitung](getting-started.md): Local-first oder GitHub-first, Vorschau, Initialisierung und Bereinigung.
<!-- skeleton-only:end -->

Klonen Sie das Repository oder öffnen Sie Ihre vorhandene lokale Kopie. Führen Sie die Befehle im Stamm aus.

```bash
# Repository klonen
git clone https://github.com/yaleksandr89/go-project-skeleton.git

# Ins Projektverzeichnis wechseln
cd go-project-skeleton
```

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
```

`gofmt -l .` darf keine Dateien ausgeben.

## Beispiel-API

`example.Repeat(value, count)` wiederholt einen String 0 bis 10 Mal einschließlich. Außerhalb des Bereichs liefert die Funktion einen leeren String und einen Fehler. Das Beispiel ist austauschbar und keine Fachlogik.

```bash
# Beispiel prüfen
go test ./example -run TestRepeat -v
```

Erwartetes Ergebnis: Die Tests sind erfolgreich.

## Dokumentation

- [Erste Schritte](getting-started.md)
- [Entwicklung](development.md)
- [Mitwirken](CONTRIBUTING.md)
- [Sicherheitsrichtlinie](SECURITY.md)

## Feedback

- Reproduzierbare Fehler: [GitHub Issues](https://github.com/yaleksandr89/go-project-skeleton/issues).
- Fragen und Ideen: [GitHub Discussions](https://github.com/yaleksandr89/go-project-skeleton/discussions).

---

<p align="center">
  Wenn das Projekt hilfreich war, geben Sie ihm einen Stern auf GitHub, damit andere Entwickler es leichter finden. 🤘
</p>
