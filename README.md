# Fenrir

**Fenrir** es una herramienta de línea de comandos que recorre de forma recursiva un directorio y reemplaza coincidencias de texto en los archivos encontrados. Soporta búsqueda literal y mediante **expresiones regulares** usando el motor **RE2** de Go.

## Instalación

```bash
go install github.com/wfrs-dev/fenrir/cmd/fenrir@latest
```

## Uso básico

```bash
frs -search "texto" -replace "nuevo" .
```

## Motor de expresiones regulares RE2

Fenrir utiliza el motor de expresiones regulares **RE2** implementado en el paquete estándar `regexp` de Go. RE2 es una biblioteca de expresiones regulares diseñada por Google que garantiza un tiempo de ejecución **lineal** en función del tamaño de la entrada, evitando el problema de **catástrofe de backtracking** presente en otros motores (como PCRE).

### Características de RE2

- **Tiempo lineal**: La ejecución siempre es proporcional al tamaño del texto de entrada, sin importar la complejidad del patrón.
- **Sin backtracking exponencial**: No sufre degradación catastrófica con patrones anidados o ambigüos.
- **Seguro para entradas no confiables**: Ideal para procesar archivos de fuentes externas donde los patrones o el texto podrían ser maliciosos.
- **Soporta grupos de captura**: Permite usar `$1`, `$2`, etc. en el texto de reemplazo.
- **Sintaxis compatible con Perl**: La mayoría de las expresiones regulares comunes funcionan sin cambios.

### Limitaciones

RE2 no soporta algunas características avanzadas:
- **Lookahead** (`(?=...)`, `(?!...)`)
- **Lookbehind** (`(?<=...)`, `(?<!...)`)
- **Backreferences** (`\1`, `\2`)
- **Atomic grouping** (`(?>...)`)

> 📖 Documentación completa de sintaxis RE2: https://github.com/google/re2/wiki/Syntax

### Uso en Fenrir

Para activar el modo de expresiones regulares se usa la bandera `-regex`. El motor compila el patrón de búsqueda usando `regexp.Compile()` y aplica el reemplazo mediante `(*Regexp).ReplaceAll()`.

```go
// internal/core/replacer.go
if cfg.Regex {
    re, err := regexp.Compile(cfg.Search)  // Compila el patrón RE2
    if err != nil {
        return nil, err
    }
    r.re = re
}

func (r *Replacer) Replace(data []byte) []byte {
    if r.regexMode {
        return r.re.ReplaceAll(data, r.replace)  // Reemplazo RE2
    }
    return bytes.ReplaceAll(data, r.search, r.replace)
}
```

## Ejemplos con expresiones regulares

### Búsqueda básica con patrón

Reemplazar todos los números de usuario con un texto fijo:

```bash
frs -regex -search "user_[0-9]+" -replace "user" -hidden .
```

### Grupos de captura

Reemplazar nombres de funciones JavaScript agregando un prefijo. El grupo `$1` captura el nombre de la función:

```bash
frs -regex -search "function ([a-zA-Z_][a-zA-Z0-9_]*)" -replace "function app_$1" --include "*.js" .
```

### Transformación de versiones

Convertir versiones semánticas al formato `v_major_minor_patch`:

```bash
frs -regex -search "v([0-9]+)\.([0-9]+)\.([0-9]+)" -replace "v$1_$2_$3" .
```

### Reemplazo literal vs expresiones regulares

**Literal** — reemplaza exactamente `foo` por `bar`:

```bash
frs -search "foo" -replace "bar" .
```

**Expresión regular** — `foo` seguido de cualquier dígito, reemplaza todo por `bar`:

```bash
frs -regex -search "foo[0-9]+" -replace "bar" .
```

### Vista previa de cambios

Usar `-dry-run` para ver qué archivos cambiarían sin aplicar cambios:

```bash
frs -regex -search "TODO" -replace "DONE" -dry-run .
```

Usar `-diff` para ver las diferencias línea por línea:

```bash
frs -regex -search "(Copyright) 2023" -replace "$1 2024" -diff --include "*.go" .
```

## Opciones

| Bandera | Descripción |
|---|---|
| `-search <TEXT>` | Texto o patrón a buscar |
| `-replace <TEXT>` | Texto de reemplazo |
| `-regex` | Activar modo de expresiones regulares RE2 |
| `-dry-run` | Mostrar archivos a modificar sin reemplazar |
| `-diff` | Mostrar diferencias sin reemplazar |
| `-silent` | No mostrar salida en consola |
| `-include <PATTERN>` | Patrón de archivos a incluir (una o más veces) |
| `-exclude <PATTERN>` | Patrón de archivos a excluir (una o más veces) |
| `-exclude-dir <DIR>` | Directorio a excluir (una o más veces) |
| `-hidden` | Incluir archivos ocultos |
| `-help` | Mostrar ayuda |

## Enlaces

- Repositorio: https://github.com/wfrs-dev/fenrir
- Documentación RE2: https://github.com/google/re2/wiki/Syntax
