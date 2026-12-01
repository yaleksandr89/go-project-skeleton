# Go Project Skeleton

[![Source](https://img.shields.io/badge/source-GitHub-blue?style=flat-square)](https://github.com/yaleksandr89/go-project-skeleton)
[![Go](https://img.shields.io/badge/Go-1.26%20%7C%201.27-00ADD8?style=flat-square)](https://go.dev/)
[![CI](https://github.com/yaleksandr89/go-project-skeleton/actions/workflows/ci.yml/badge.svg)](https://github.com/yaleksandr89/go-project-skeleton/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-MIT-brightgreen?style=flat-square)](LICENSE)

![Обложка шаблона Go-проекта](docs/assets/go-project-skeleton-readme-cover.png)

## Выберите язык

| Русский | English | Español | 中文 | Français | Deutsch |
| --- | --- | --- | --- | --- | --- |
| **Русский** | [English](docs/langs/en/README.md) | [Español](docs/langs/es/README.md) | [中文](docs/langs/zh/README.md) | [Français](docs/langs/fr/README.md) | [Deutsch](docs/langs/de/README.md) |

Стартовый код самостоятельного Go-проекта с Go Modules, тестами, проверкой формата и настроенным GitHub Actions. Тип проекта (HTTP, CLI или другой) выбирается при разработке; готовой прикладной точки входа нет.

## Требования

- Go 1.26 или 1.27; для разработки используйте последний стабильный патч Go 1.27.
- Git для работы с репозиторием.
- В начальном проекте нет внешних модулей; отдельная установка зависимостей не нужна.

## Быстрый старт

<!-- skeleton-only:start -->
Создаёте новый проект из шаблона? См. [пошаговую инструкцию](docs/langs/ru/getting-started.md): Local-first или GitHub-first, предварительный просмотр, инициализация и очистка.
<!-- skeleton-only:end -->

Клонируйте репозиторий или откройте существующую локальную копию. Выполняйте команды из корня.

```bash
# Скачать репозиторий
git clone https://github.com/yaleksandr89/go-project-skeleton.git

# Перейти в каталог проекта
cd go-project-skeleton
```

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
```

В списке `gofmt -l .` не должно быть файлов.

## Демонстрационный API

`example.Repeat(value, count)` повторяет строку от 0 до 10 раз включительно. При выходе за диапазон возвращает пустую строку и ошибку. Это заменяемый пример, а не предметная логика проекта.

Запустите демонстрацию из корня репозитория. Первый аргумент задаёт строку, второй — число повторений.

```bash
# Повторить строку три раза
go run ./examples/repeat "Hi" 3
```

```text
HiHiHi
```

```bash
# Повторить строку девять раз
go run ./examples/repeat "Hi" 9
```

```text
HiHiHiHiHiHiHiHiHi
```

```bash
# Проверить ошибку при выходе за допустимый диапазон
go run ./examples/repeat "Hi" 99
```

Ожидаемый результат ошибки (код завершения 1):

```text
Error: count must be between 0 and 10
exit status 1
```

Без двух аргументов программа выводит подсказку `Usage: repeat <value> <count>`. Если число повторений не является целым числом, выводится `Error: count must be an integer`. В обоих случаях код завершения равен 1.

```bash
# Проверить пример
go test ./example -run TestRepeat -v
```

Ожидаемый результат: тесты проходят.

## Документация

- [Начало работы](docs/langs/ru/getting-started.md)
- [Разработка](docs/langs/ru/development.md)
- [Участие в разработке](.github/CONTRIBUTING.md)
- [Политика безопасности](.github/SECURITY.md)

## Обратная связь

- Воспроизводимые ошибки: [GitHub Issues](https://github.com/yaleksandr89/go-project-skeleton/issues).
- Вопросы и идеи: [GitHub Discussions](https://github.com/yaleksandr89/go-project-skeleton/discussions).

---

<p align="center">
  Если проект оказался полезен, поставьте звезду на GitHub — так его будет проще найти другим разработчикам. 🤘
</p>
