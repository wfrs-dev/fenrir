package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"

	"github.com/wfrs-dev/fenrir/internal/core"
)

const Usage = `
Fenrir %s

Recorre de forma recursiva la ruta indicada y reemplaza
    coincidencias en los archivos encontrados.

Uso:
    frs [opciones] directorio

Opciones:
    -search <TEXT>         Texto a buscar
    -replace <TEXT>        Texto de reemplazo
    -regex                 Al activarse, se usa expresiones regulares basadas
                             en RE2
    -dry-run               Muestra los archivos a modificar, pero no los reemplaza
    -diff                  Muestra los cambios que se van a realizar en los archivos,
                             pero no los reemplaza
    -silent                No mostrar ninguna salida en la consola
    -include <PATTERN>     Patrones de archivos a incluir, puede especificarse más de una vez
    -exclude <PATTERN>     Patrones de archivos a excluir, puede especificarse más de una vez
    -exclude-dir <PATTERN> Nombre de directorio a excluir, puede especificarse más de una vez
    -hidden                Buscar en archivos ocultos
    -help                  Muestra este mensaje de ayuda

Ejemplos:
    > Reemplazo literal:

        frs -search "foo" -replace "bar" --include "*.go" --include "*.md" .

    > Reemplazo usando expresiones regulares:

        frs -regex -search "user_[0-9]+" -replace "user" -hidden .

    > Utilizando grupos de captura:

        frs -regex -search "func ([A-Za-z0-9_]+)" -replace "function $1" .

Más información:
    - Repositorio: https://github.com/wfrs-dev/fenrir
    - Documentación RE2: https://github.com/google/re2/wiki/Syntax
`

var Version = "vDevel"

func main() {
	var cfg core.Config

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, Usage, Version)
	}

	flag.StringVar(&cfg.Search, "search", "", "Texto a buscar")
	flag.StringVar(&cfg.Replace, "replace", "", "Texto de reemplazo")
	flag.BoolVar(&cfg.Regex, "regex", false, "Usar expresiones regulares")
	flag.BoolVar(&cfg.DryRun, "dry-run", false, "Muestra los archivos a modificar, pero no los reemplaza")
	flag.BoolVar(&cfg.ShowDiff, "diff", false, "Muestra los cambios que se van a realizar en los archivos, pero no los reemplaza")
	flag.BoolVar(&cfg.Silent, "silent", false, "No mostrar ninguna salida en la consola")
	flag.BoolVar(&cfg.Hidden, "hidden", false, "Ignorar archivos ocultos")
	flag.Var(&cfg.Includes, "include", "Patrones de archivos a incluir, puede especificarse más de una vez")
	flag.Var(&cfg.Excludes, "exclude", "Patrones de archivos a excluir, puede especificarse más de una vez")
	flag.Var(&cfg.ExcludeDirs, "exclude-dir", "Nombre de directorio a excluir, puede especificarse más de una vez")

	flag.Parse()

	cfg.Root = flag.Arg(0)
	if cfg.Root == "" {
		log.Fatal("No se especificó el directorio a buscar")
	}
	if !dirExists(cfg.Root) {
		log.Fatalf("Directorio `%s` no existe", cfg.Root)
	}

	cfg.Workers = runtime.NumCPU()

	var err error
	if cfg.ShowDiff {
		err = core.RunDiff(cfg)
	} else {
		err = core.Run(cfg)
	}
	if err != nil {
		log.Fatal(err)
	}
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return false
	}

	return info.IsDir()
}
