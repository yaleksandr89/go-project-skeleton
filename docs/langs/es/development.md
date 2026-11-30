# Desarrollo

## Entorno de desarrollo

Ejecute los comandos desde la raíz. Versione `go.mod`; añada `go.sum` cuando lo generen dependencias reales. CI comprueba Go 1.26 y 1.27 en Linux y Windows. El cambio automático de toolchain está desactivado en CI.

## Comandos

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

## Archivos y comprobaciones

`gofmt -w example` formatea los archivos fuente de `example`. `go mod tidy -diff` muestra los cambios necesarios sin escribirlos. Revise `go.mod` y `go.sum` al añadir dependencias. No incluya `.build/` ni secretos en commits ni suba informes de cobertura a servicios externos.

### Cobertura local

```bash
# Crear el directorio del informe y medir la cobertura del ejemplo
mkdir -p .build
go test -coverprofile=.build/coverage.out ./example
go tool cover -func=.build/coverage.out
```

## Reglas de desarrollo

- Use Go idiomático, `gofmt`, errores explícitos, identificadores ingleses y nombres de paquetes claros.
- Prefiera la biblioteca estándar; añada dependencias y arquitectura solo si hacen falta.
- Escriba pruebas deterministas del comportamiento normal, errores y regresiones.
- Actualice las pruebas al reemplazar el ejemplo.
