# Начало работы

<!-- skeleton-only:start -->
## Создание проекта

> [!IMPORTANT]
> Сохраните эту инструкцию вне новой копии или откройте её в исходном репозитории: при инициализации локальная инструкция изменится. Выберите один сценарий создания и один режим инициализации. При ошибке остановитесь. Перед push проверьте remote; имя основной ветки в Git и GitHub должно совпадать с `--branch`. Команды Git и очистки рассчитаны на Bash (на Windows используйте Git Bash).

## Local-first

Local-first: скачайте [ZIP master](https://github.com/yaleksandr89/go-project-skeleton/archive/refs/heads/master.zip), распакуйте в новый каталог `my-project`. Не используйте Fork. Начните независимую историю; добавление исходных файлов в индекс позволит сравнить изменения.

```bash
cd my-project &&
git init -b master &&
git add -- .
```

## GitHub-first

GitHub-first: откройте [Use this template](https://github.com/yaleksandr89/go-project-skeleton/generate), выберите Create a new repository, укажите владельца, `my-project`, видимость и выключите Include all branches. Клонируйте новый репозиторий; рабочее дерево должно быть чистым, ветка — master.

```bash
git clone -o github git@github.com:example-owner/my-project.git &&
cd my-project &&
git status &&
git branch --show-current
```

```bash
git switch -c chore/initialize-project
```

## Инициализация

Выполняйте из корня новой копии. Обязательные параметры: `--repo` (имя репозитория) и `--description` (однострочное описание на английском). Необязательные: `--owner` (по умолчанию `yaleksandr89`), `--display` (отображаемое название), `--branch` (по умолчанию `master`). Путь модуля выводится из owner/repo. Имена ограничены безопасным подмножеством GitHub и Go; точные ограничения показывает `--help`. Initializer не вызывает Git, внешние программы или сеть.

### Предварительная проверка и применение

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

Интерактивный режим вместо командного: запись только после ответа `yes`.

```bash
go run ./tools/initializer
```

## После инициализации

> [!WARNING]
> После `Initialization applied.` проверьте diff. Идентификаторы заменены, ссылки на обложку шаблона (если они есть) удалены из README. При частичной ошибке записи проверьте список изменённых файлов; не повторяйте инициализацию поверх частичного результата. Удаляйте файлы только в производном проекте. При смене владельца проверьте лицензионную атрибуцию и funding.

```bash
git diff --stat
git diff --check
git diff
```

### Удаление одноразовых файлов

Local-first с исходниками в индексе, но без первого коммита:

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

GitHub-first с существующим начальным коммитом:

```bash
git rm -- tools/initializer/main.go tools/initializer/initializer.go \
  tools/initializer/initializer_test.go tools/initialization-map.json &&
git rm --ignore-unmatch -- docs/assets/go-project-skeleton-readme-cover.png
```

Замените пример предметной логикой и обновите тесты, метаданные, документацию и обложки по назначению проекта. Выполните проверки из раздела «Разработка».

```bash
# Проверить версию Go
go version

# Показать файлы, требующие форматирования
gofmt -l .

# Проверить изменения модульных файлов без записи
go mod tidy -diff

# Запустить тесты
go test ./...

# Проверить код
go vet ./...

# Собрать пакеты
go build ./...

# Проверить пробельные ошибки
git diff --check
```

В списке `gofmt -l .` не должно быть файлов.

```bash
git add -u
git diff --cached --stat
git diff --cached --check
git diff --cached
```

## Первый commit и push

Local-first: создайте пустой репозиторий GitHub без README, LICENSE и .gitignore. Настройте доступные General, Actions и Security перед push; затем подключите проверенный remote.

```bash
git commit -S -m "feat: инициализировать Go-проект"
git remote add github git@github.com:example-owner/my-project.git
git remote -v
```

```bash
git push -u github master
```

GitHub-first: remote уже есть, отправьте ветку, создайте PR в master, дождитесь CI и выполните merge. Не переписывайте историю начального коммита GitHub.

```bash
git commit -S -m "feat: инициализировать Go-проект"
git remote -v
```

```bash
git push -u github chore/initialize-project
```
<!-- skeleton-only:end -->

Склонируйте репозиторий или откройте существующую локальную копию. Установите Go, определите назначение, точку входа и предметную логику. Выполните проверки из раздела [«Разработка»](development.md).

## Настройки GitHub и первый CI

GitHub Template Repository копирует файлы, но не настройки, Secrets и Variables. Настройте General, Actions и Advanced Security до первого push; добавьте Rulesets после первого успешного CI, когда известны имена checks. Доступность настроек зависит от видимости, тарифа и прав.

Параметры настройки приведены с английскими названиями из GitHub UI. В Actions выберите фактического владельца; для tag ruleset используйте Add target → Include by pattern → `v*`.

### General

| Настройка | Значение |
| --- | --- |
| Issues | ON |
| Discussions | ON |
| Sponsorships | ON (при настроенном funding) |
| Preserve this repository | ON |
| Enable release immutability | ON |
| Wikis | OFF |
| Projects | OFF |
| Allow merge commits | ON |
| Automatically delete head branches | ON |
| Allow squash merging | OFF |
| Allow rebase merging | OFF |
| Allow auto-merge | OFF |
| Template repository | ON (только шаблон), OFF (производный проект) |
| Topics | По проекту |
| Social preview | По проекту |

### Actions → General

| Настройка | Значение |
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

| Настройка | Protect master | Protect release tags (если используются) |
| --- | --- | --- |
| Enforcement status | Active | Active |
| Bypass list | Пустой | Пустой |
| Target | Основная ветка | `v*` |
| Restrict creations | OFF | OFF |
| Restrict updates | OFF | ON |
| Restrict deletions | ON | ON |
| Block force pushes | ON | ON |
| Require signed commits | ON | — |
| Require a pull request before merging | ON | — |
| Required approvals (один владелец) | 0 | — |
| Allowed merge methods | Merge | — |
| Require status checks to pass | Фактические успешные checks | — |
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

| Настройка | Значение |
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
| CodeQL analysis | Не настроено |
| Dependabot version updates | Не настроено |
| Check runs failure threshold | High or higher / Only errors |

В Actions → CI → Run workflow можно запустить проверку вручную. Проверьте CI для PR и master. Ожидаются четыре quality checks: две версии Go на двух ОС. Не назначайте обязательными отсутствующие checks. Для временного smoke-проекта не создавайте теги или релизы. Для реального релиза требуется отдельное решение владельца.
