# Go Project Skeleton

[![Source](https://img.shields.io/badge/source-GitHub-blue?style=flat-square)](https://github.com/yaleksandr89/go-project-skeleton)
[![Go](https://img.shields.io/badge/Go-1.26%20%7C%201.27-00ADD8?style=flat-square)](https://go.dev/)
[![CI](https://github.com/yaleksandr89/go-project-skeleton/actions/workflows/ci.yml/badge.svg)](https://github.com/yaleksandr89/go-project-skeleton/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-MIT-brightgreen?style=flat-square)](../../../LICENSE)

![Portada de la plantilla de proyectos Go](../../assets/go-project-skeleton-readme-cover.png)

## Elija un idioma

| Русский | English | Español | 中文 | Français | Deutsch |
| --- | --- | --- | --- | --- | --- |
| [Русский](../../../README.md) | [English](../en/README.md) | **Español** | [中文](../zh/README.md) | [Français](../fr/README.md) | [Deutsch](../de/README.md) |

Código inicial para un proyecto Go independiente con Go Modules, pruebas, comprobaciones de formato y GitHub Actions. El tipo de proyecto (HTTP, CLI u otro) se elige durante el desarrollo; no se incluye un punto de entrada.

## Requisitos

- Go 1.26 o 1.27; use la última revisión estable de Go 1.27 para desarrollar.
- Git para trabajar con el repositorio.
- El proyecto inicial no usa módulos externos; no hace falta instalar dependencias por separado.

## Inicio rápido

<!-- skeleton-only:start -->
¿Va a crear un proyecto desde esta plantilla? Consulte la [guía paso a paso](getting-started.md): Local-first o GitHub-first, vista previa, inicialización y limpieza.
<!-- skeleton-only:end -->

Clone el repositorio o abra su copia local existente. Ejecute los comandos desde la raíz.

```bash
# Clonar el repositorio
git clone https://github.com/yaleksandr89/go-project-skeleton.git

# Entrar en el directorio del proyecto
cd go-project-skeleton
```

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
```

`gofmt -l .` no debe listar archivos.

## API de ejemplo

`example.Repeat(value, count)` repite una cadena de 0 a 10 veces inclusive. Fuera de ese intervalo devuelve una cadena vacía y un error. Es un ejemplo reemplazable, no lógica de dominio.

Ejecute el ejemplo desde la raíz del repositorio. El primer argumento es la cadena y el segundo, el número de repeticiones.

```bash
# Repetir la cadena tres veces
go run ./examples/repeat "Hi" 3
```

```text
HiHiHi
```

```bash
# Repetir la cadena nueve veces
go run ./examples/repeat "Hi" 9
```

```text
HiHiHiHiHiHiHiHiHi
```

```bash
# Comprobar el error con un número fuera del intervalo permitido
go run ./examples/repeat "Hi" 99
```

Error esperado (código de salida 1):

```text
Error: count must be between 0 and 10
exit status 1
```

Si no recibe exactamente dos argumentos, el programa muestra `Usage: repeat <value> <count>`. Si el número de repeticiones no es entero, muestra `Error: count must be an integer`. En ambos casos termina con el código 1.

```bash
# Comprobar el ejemplo
go test ./example -run TestRepeat -v
```

Resultado esperado: las pruebas pasan.

## Documentación

- [Primeros pasos](getting-started.md)
- [Desarrollo](development.md)
- [Contribuir](CONTRIBUTING.md)
- [Política de seguridad](SECURITY.md)

## Comentarios y soporte

- Errores reproducibles: [GitHub Issues](https://github.com/yaleksandr89/go-project-skeleton/issues).
- Preguntas e ideas: [GitHub Discussions](https://github.com/yaleksandr89/go-project-skeleton/discussions).

---

<p align="center">
  Si el proyecto le resultó útil, dele una estrella en GitHub para que otros desarrolladores lo encuentren más fácilmente. 🤘
</p>
