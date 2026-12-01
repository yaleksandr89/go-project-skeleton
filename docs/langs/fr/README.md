# Go Project Skeleton

[![Source](https://img.shields.io/badge/source-GitHub-blue?style=flat-square)](https://github.com/yaleksandr89/go-project-skeleton)
[![Go](https://img.shields.io/badge/Go-1.26%20%7C%201.27-00ADD8?style=flat-square)](https://go.dev/)
[![CI](https://github.com/yaleksandr89/go-project-skeleton/actions/workflows/ci.yml/badge.svg)](https://github.com/yaleksandr89/go-project-skeleton/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-MIT-brightgreen?style=flat-square)](../../../LICENSE)

![Couverture du modèle de projet Go](../../assets/go-project-skeleton-readme-cover.png)

## Choisissez une langue

| Русский | English | Español | 中文 | Français | Deutsch |
| --- | --- | --- | --- | --- | --- |
| [Русский](../../../README.md) | [English](../en/README.md) | [Español](../es/README.md) | [中文](../zh/README.md) | **Français** | [Deutsch](../de/README.md) |

Code initial d’un projet Go autonome avec Go Modules, tests, vérification du formatage et GitHub Actions. Le type de projet (HTTP, CLI ou autre) est choisi pendant le développement ; aucun point d’entrée applicatif n’est fourni.

## Prérequis

- Go 1.26 ou 1.27 ; utilisez le dernier correctif stable de Go 1.27 pour développer.
- Git pour travailler avec le dépôt.
- Le projet initial ne contient aucun module externe ; aucune installation séparée de dépendances n’est nécessaire.

## Démarrage rapide

<!-- skeleton-only:start -->
Vous créez un projet depuis ce modèle ? Suivez le [guide pas à pas](getting-started.md) : Local-first ou GitHub-first, prévisualisation, initialisation et nettoyage.
<!-- skeleton-only:end -->

Clonez le dépôt ou ouvrez votre copie locale existante. Exécutez les commandes depuis la racine.

```bash
# Cloner le dépôt
git clone https://github.com/yaleksandr89/go-project-skeleton.git

# Entrer dans le répertoire du projet
cd go-project-skeleton
```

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

## API exemple

`example.Repeat(value, count)` répète une chaîne de 0 à 10 fois incluses. Hors intervalle, elle renvoie une chaîne vide et une erreur. Cet exemple est remplaçable et ne constitue pas la logique métier.

Exécutez la démonstration depuis la racine du dépôt. Le premier argument est la chaîne et le second le nombre de répétitions.

```bash
# Répéter la chaîne trois fois
go run ./examples/repeat "Hi" 3
```

```text
HiHiHi
```

```bash
# Répéter la chaîne neuf fois
go run ./examples/repeat "Hi" 9
```

```text
HiHiHiHiHiHiHiHiHi
```

```bash
# Vérifier l’erreur lorsque le nombre est hors limites
go run ./examples/repeat "Hi" 99
```

Erreur attendue (code de sortie 1) :

```text
Error: count must be between 0 and 10
exit status 1
```

Si le nombre d’arguments diffère de deux, le programme affiche `Usage: repeat <value> <count>`. Si le nombre de répétitions n’est pas un entier, il affiche `Error: count must be an integer`. Dans les deux cas, le code de sortie est 1.

```bash
# Vérifier l’exemple
go test ./example -run TestRepeat -v
```

Résultat attendu : les tests réussissent.

## Documentation

- [Premiers pas](getting-started.md)
- [Développement](development.md)
- [Contribuer](CONTRIBUTING.md)
- [Politique de sécurité](SECURITY.md)

## Retours

- Bugs reproductibles: [GitHub Issues](https://github.com/yaleksandr89/go-project-skeleton/issues).
- Questions et idées: [GitHub Discussions](https://github.com/yaleksandr89/go-project-skeleton/discussions).

---

<p align="center">
  Si le projet vous a été utile, attribuez-lui une étoile sur GitHub pour aider les autres développeurs à le trouver. 🤘
</p>
