# Политика безопасности

## Выберите язык

| Русский | English | Español | 中文 | Français | Deutsch |
| --- | --- | --- | --- | --- | --- |
| **Русский** | [English](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/en/SECURITY.md) | [Español](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/es/SECURITY.md) | [中文](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/zh/SECURITY.md) | [Français](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/fr/SECURITY.md) | [Deutsch](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/de/SECURITY.md) |

Стабильные релизы пока не опубликованы; сообщения принимаются для актуальной основной ветки.

Уязвимости могут затрагивать фактический контракт кода и цепочку поставки (Go Modules, CI и исходники).

<!-- skeleton-only:start -->
Граница безопасности шаблона включает локальную инициализацию файлов и цепочку поставки (Go Modules, CI и исходники). Запускайте initializer только в доверенной копии шаблона, предназначенной для создания нового проекта.
<!-- skeleton-only:end -->

## Как сообщить об уязвимости

Используйте [форму приватного сообщения об уязвимости](https://github.com/yaleksandr89/go-project-skeleton/security/advisories/new), если она доступна. Если форма недоступна, запросите приватный канал в публичном Issue без технических деталей.

Подготовьте SHA коммита, версию Go и ОС, описание влияния, минимальное воспроизведение на синтетических данных, ожидаемое и фактическое поведение. Не отправляйте токены, приватные файлы или эксплойты. Согласуйте раскрытие с сопровождающим; фиксированный SLA и bounty не обещаются.
