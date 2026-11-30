# Contribuer

## Choisissez une langue

| Русский | English | Español | 中文 | Français | Deutsch |
| --- | --- | --- | --- | --- | --- |
| [Русский](https://github.com/yaleksandr89/go-project-skeleton/blob/master/.github/CONTRIBUTING.md) | [English](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/en/CONTRIBUTING.md) | [Español](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/es/CONTRIBUTING.md) | [中文](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/zh/CONTRIBUTING.md) | **Français** | [Deutsch](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/de/CONTRIBUTING.md) |

Signalez les bugs dans [Issues](https://github.com/yaleksandr89/go-project-skeleton/issues) ; pour les vulnérabilités, suivez la [politique de sécurité](https://github.com/yaleksandr89/go-project-skeleton/security/policy).

## Avant d’ouvrir une PR

- Discutez des changements importants d’API, de compatibilité, de dépendances et de sécurité avant leur mise en œuvre.
- Créez une branche dédiée et utilisez des Conventional Commits signés avec une description en russe.
- Examinez le diff complet, lancez les vérifications et indiquez les résultats et limites réels.
- Synchronisez les six langues ; utilisez uniquement des données synthétiques.
- Ne divulguez ni secrets ni détails de vulnérabilités dans les issues publics.

Voir [Développement](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/fr/development.md) pour les commandes et règles de code.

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
