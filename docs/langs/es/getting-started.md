# Primeros pasos

<!-- skeleton-only:start -->
## Crear un proyecto

> [!IMPORTANT]
> Guarde esta guía fuera de la nueva copia o ábrala en el repositorio de origen: la inicialización cambia la guía local. Elija un escenario de creación y un modo de inicialización. Deténgase ante errores. Verifique el remote antes del push; la rama principal de Git y GitHub debe coincidir con `--branch`. Los comandos de Git y limpieza usan Bash (Git Bash en Windows).

## Local-first

Local-first: descargue el [ZIP de master](https://github.com/yaleksandr89/go-project-skeleton/archive/refs/heads/master.zip) y extráigalo en `my-project`. No use Fork. Inicie un historial independiente; añadir los archivos originales al índice permite revisar los cambios.

```bash
cd my-project &&
git init -b master &&
git add -- .
```

## GitHub-first

GitHub-first: abra [Use this template](https://github.com/yaleksandr89/go-project-skeleton/generate), elija Create a new repository, indique propietario, `my-project`, visibilidad y desactive Include all branches. Clone el repositorio nuevo; el árbol debe estar limpio y la rama ser master.

```bash
git clone -o github git@github.com:example-owner/my-project.git &&
cd my-project &&
git status &&
git branch --show-current
```

```bash
git switch -c chore/initialize-project
```

## Inicialización

Ejecute desde la raíz de la nueva copia. Opciones obligatorias: `--repo` (nombre del repositorio) y `--description` (descripción en inglés de una línea). Opcionales: `--owner` (por defecto `yaleksandr89`), `--display` (nombre visible), `--branch` (por defecto `master`). La ruta del módulo se deriva de owner/repo. Los nombres usan un subconjunto seguro de GitHub y Go; consulte `--help`. El inicializador no invoca Git, programas externos ni la red.

### Vista previa y aplicación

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

Modo interactivo en lugar de opciones: solo escribe tras responder `yes`.

```bash
go run ./tools/initializer
```

## Después de inicializar

> [!WARNING]
> Tras `Initialization applied.`, revise el diff. Se han sustituido los identificadores y eliminado los enlaces a la portada de la plantilla de los README, si los había. Si falla una escritura parcial, revise los archivos modificados indicados; no repita sobre un resultado parcial. Elimine archivos solo en el proyecto derivado. Si cambia el propietario, revise atribución y financiación.

```bash
git diff --stat
git diff --check
git diff
```

### Eliminar archivos exclusivos de la plantilla

Local-first con archivos originales en el índice y sin primer commit:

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

GitHub-first con un commit inicial existente:

```bash
git rm -- tools/initializer/main.go tools/initializer/initializer.go \
  tools/initializer/initializer_test.go tools/initialization-map.json &&
git rm --ignore-unmatch -- docs/assets/go-project-skeleton-readme-cover.png
```

Sustituya el ejemplo por la lógica de dominio y adapte pruebas, metadatos, documentación y portadas al proyecto. Ejecute las comprobaciones de Desarrollo.

```bash
# Comprobar la versión de Go
go version

# Listar archivos que necesitan formato
gofmt -l .

# Comprobar cambios de módulo sin escribir
go mod tidy -diff

# Ejecutar pruebas
go test ./...

# Analizar el código
go vet ./...

# Compilar paquetes
go build ./...

# Comprobar errores de espacios
git diff --check
```

`gofmt -l .` no debe listar archivos.

```bash
git add -u
git diff --cached --stat
git diff --cached --check
git diff --cached
```

## Primer commit y push

Local-first: cree un repositorio vacío en GitHub sin README, LICENSE ni .gitignore. Configure General, Actions y Security antes del push y conecte el remote verificado.

```bash
git commit -S -m "feat: инициализировать Go-проект"
git remote add github git@github.com:example-owner/my-project.git
git remote -v
```

```bash
git push -u github master
```

GitHub-first: el remote ya existe; envíe la rama, abra un PR a master, espere CI y haga merge. No reescriba el commit inicial de GitHub.

```bash
git commit -S -m "feat: инициализировать Go-проект"
git remote -v
```

```bash
git push -u github chore/initialize-project
```
<!-- skeleton-only:end -->

Clone el repositorio o abra una copia existente. Instale Go y defina propósito, punto de entrada y lógica de dominio. Ejecute las comprobaciones de [Desarrollo](development.md).

## Configuración de GitHub y primer CI

GitHub Template Repository copia archivos, no ajustes, Secrets ni Variables. Configure General, Actions y Advanced Security antes del primer push; añada Rulesets tras el primer CI correcto cuando conozca los nombres de checks. La disponibilidad depende de visibilidad, plan y permisos.

Los ajustes conservan los nombres en inglés de la interfaz de GitHub. En Actions elija al propietario real; para etiquetas use Add target → Include by pattern → `v*`.

### General

| Ajuste | Valor |
| --- | --- |
| Issues | ON |
| Discussions | ON |
| Sponsorships | ON (si hay financiación configurada) |
| Preserve this repository | ON |
| Enable release immutability | ON |
| Wikis | OFF |
| Projects | OFF |
| Allow merge commits | ON |
| Automatically delete head branches | ON |
| Allow squash merging | OFF |
| Allow rebase merging | OFF |
| Allow auto-merge | OFF |
| Template repository | ON (solo plantilla), OFF (proyecto derivado) |
| Topics | Según el proyecto |
| Social preview | Según el proyecto |

### Actions → General

| Ajuste | Valor |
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

| Ajuste | Protect master | Protect release tags (si se usan) |
| --- | --- | --- |
| Enforcement status | Active | Active |
| Bypass list | Vacío | Vacío |
| Target | Rama principal | `v*` |
| Restrict creations | OFF | OFF |
| Restrict updates | OFF | ON |
| Restrict deletions | ON | ON |
| Block force pushes | ON | ON |
| Require signed commits | ON | — |
| Require a pull request before merging | ON | — |
| Required approvals (un responsable) | 0 | — |
| Allowed merge methods | Merge | — |
| Require status checks to pass | Checks correctos reales | — |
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

| Ajuste | Valor |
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
| CodeQL analysis | Sin configurar |
| Dependabot version updates | Sin configurar |
| Check runs failure threshold | High or higher / Only errors |

Use Actions → CI → Run workflow para ejecutar CI manualmente. Compruebe CI en PR y master. Se esperan cuatro controles: dos versiones de Go en dos sistemas. No exija checks inexistentes. No cree etiquetas ni releases en proyectos de prueba temporales. Un release real requiere una decisión del propietario.
