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
    -search <TEXT>       Texto a buscar
    -replace <TEXT>      Texto de reemplazo
    -regex               Al activarse, se usa expresiones regulares basadas
	                       en RE2
    -dry-run             No reemplaza los archivos, solo muestra los cambios
    -help                Muestra este mensaje de ayuda

Ejemplos:
    > Reemplazo literal:

        frs -search "foo" -replace "bar" .

    > Reemplazo usando expresiones regulares:

        frs -regex -search "user_[0-9]+" -replace "user" .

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

	flag.StringVar(&cfg.Root, "root", ".", "Directorio a buscar")
	flag.StringVar(&cfg.Search, "search", "", "Texto a buscar")
	flag.StringVar(&cfg.Replace, "replace", "", "Texto de reemplazo")
	flag.BoolVar(&cfg.Regex, "regex", false, "Usar expresiones regulares")

	flag.Parse()

	cfg.Workers = runtime.NumCPU()

	err := core.Run(cfg)
	if err != nil {
		log.Fatal(err)
	}
}
