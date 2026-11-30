# Entwicklung

## Entwicklungsumgebung

Führen Sie Befehle im Repository-Stamm aus. Verfolgen Sie `go.mod` in Git; fügen Sie `go.sum` hinzu, sobald reale Abhängigkeiten die Datei erzeugen. CI prüft Go 1.26 und 1.27 auf Linux und Windows. Der automatische Toolchain-Wechsel ist in CI deaktiviert.

## Befehle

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

## Dateien und Prüfungen

`gofmt -w example` formatiert Quelldateien im Verzeichnis `example`. `go mod tidy -diff` zeigt notwendige Änderungen an Moduldateien an, ohne sie zu schreiben. Prüfen Sie `go.mod` und `go.sum` beim Hinzufügen von Abhängigkeiten. Committen Sie weder `.build/` noch Geheimnisse. Laden Sie lokale Abdeckungsberichte nicht in externe Dienste hoch.

### Lokale Testabdeckung

```bash
# Berichtsverzeichnis anlegen und Abdeckung des Beispiels messen
mkdir -p .build
go test -coverprofile=.build/coverage.out ./example
go tool cover -func=.build/coverage.out
```

## Entwicklungsregeln

- Verwenden Sie idiomatisches Go, `gofmt`, explizite Fehlerbehandlung, englische Bezeichner und klare Paketnamen.
- Bevorzugen Sie die Standardbibliothek; fügen Sie Abhängigkeiten und Architektur nur bei Bedarf hinzu.
- Schreiben Sie deterministische Tests für normales Verhalten, Fehler und Regressionen.
- Passen Sie die Tests an, wenn Sie das Beispiel ersetzen.
