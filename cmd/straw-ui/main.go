// straw-ui complementa o `straw` em bash: doctor e tools. Será aposentado quando o `straw` em Go o substituir.
package main

import (
	"os"

	"github.com/lukymew/strawdotez/internal/cli"
)

// version é preenchida no build: -ldflags "-X main.version=v1.2.0".
var version = "dev"

func main() {
	os.Exit(cli.Run("straw-ui", version, os.Args[1:], nil))
}
