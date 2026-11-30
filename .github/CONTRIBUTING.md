# Участие в разработке

## Выберите язык

| Русский | English | Español | 中文 | Français | Deutsch |
| --- | --- | --- | --- | --- | --- |
| **Русский** | [English](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/en/CONTRIBUTING.md) | [Español](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/es/CONTRIBUTING.md) | [中文](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/zh/CONTRIBUTING.md) | [Français](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/fr/CONTRIBUTING.md) | [Deutsch](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/de/CONTRIBUTING.md) |

Об ошибках сообщайте через [Issues](https://github.com/yaleksandr89/go-project-skeleton/issues); для уязвимостей используйте [политику безопасности](https://github.com/yaleksandr89/go-project-skeleton/security/policy).

## Перед открытием PR

- Обсудите существенные изменения API, совместимости, зависимости и безопасность до реализации.
- Создайте ветку по задаче; используйте подписанные Conventional Commits с русским описанием.
- Проверьте полный diff, выполните проверки ниже и укажите фактические результаты и ограничения.
- Синхронизируйте шесть локалей; используйте только синтетические данные.
- Не раскрывайте секреты или детали уязвимости в открытых задачах.

Команды и требования к коду описаны в разделе [«Разработка»](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/ru/development.md).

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
