# Contribuir

## Elija un idioma

| Русский | English | Español | 中文 | Français | Deutsch |
| --- | --- | --- | --- | --- | --- |
| [Русский](https://github.com/yaleksandr89/go-project-skeleton/blob/master/.github/CONTRIBUTING.md) | [English](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/en/CONTRIBUTING.md) | **Español** | [中文](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/zh/CONTRIBUTING.md) | [Français](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/fr/CONTRIBUTING.md) | [Deutsch](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/de/CONTRIBUTING.md) |

Comunique errores en [Issues](https://github.com/yaleksandr89/go-project-skeleton/issues); para vulnerabilidades, siga la [política de seguridad](https://github.com/yaleksandr89/go-project-skeleton/security/policy).

## Antes de abrir un PR

- Debata los cambios sustanciales de API, compatibilidad, dependencias y seguridad antes de implementarlos.
- Cree una rama para la tarea y use Conventional Commits firmados con descripciones en ruso.
- Revise el diff completo, ejecute las comprobaciones y comunique los resultados y limitaciones reales.
- Sincronice los seis idiomas; use únicamente datos sintéticos.
- No revele secretos ni detalles de vulnerabilidades en issues públicos.

Consulte [Desarrollo](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/es/development.md) para conocer los comandos y las reglas de código.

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
