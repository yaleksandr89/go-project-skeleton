# Développement

## Environnement de développement

Exécutez les commandes depuis la racine. Versionnez `go.mod` ; ajoutez `go.sum` lorsqu’il est généré par de vraies dépendances. CI vérifie Go 1.26 et 1.27 sous Linux et Windows. Le changement automatique de toolchain est désactivé dans CI.

## Commandes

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
```

`gofmt -l .` ne doit lister aucun fichier.

## Fichiers et vérifications

`gofmt -w example` formate les sources du répertoire `example`. `go mod tidy -diff` affiche les modifications nécessaires des fichiers de module sans les écrire. Vérifiez `go.mod` et `go.sum` lorsque vous ajoutez des dépendances. Ne commitez ni `.build/` ni secrets. N’envoyez pas les rapports de couverture vers des services externes.

### Couverture locale

```bash
# Créer le dossier de rapport et mesurer la couverture de l’exemple
mkdir -p .build
go test -coverprofile=.build/coverage.out ./example
go tool cover -func=.build/coverage.out
```

## Règles de développement

- Utilisez Go idiomatique, `gofmt`, la gestion explicite des erreurs, des identifiants anglais et des noms de paquets clairs.
- Préférez la bibliothèque standard ; ajoutez dépendances et architecture selon les besoins.
- Écrivez des tests déterministes du comportement normal, des erreurs et des régressions.
- Adaptez les tests lorsque vous remplacez l’exemple.
