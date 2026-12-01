// straw: comando único do strawdotez. Sem argumentos abre a tela inicial.
// Telas ainda não portadas para Go delegam ao script bash (plano B).
package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/lukymew/strawdotez/internal/cli"
	"github.com/lukymew/strawdotez/internal/data"
	"github.com/lukymew/strawdotez/internal/proc"
	"github.com/lukymew/strawdotez/internal/ui"
)

// version é preenchida no build: -ldflags "-X main.version=v1.2.0".
var version = "dev"

func main() {
	os.Exit(cli.Run("straw", version, os.Args[1:], home))
}

// bashScript é o caminho do straw em bash.
func bashScript() string {
	if p := os.Getenv("STRAW_BASH"); p != "" {
		return p
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".local", "bin", "straw")
}

// delegate roda o straw em bash com o subcomando. STRAW_NO_BIN evita que ele volte para cá.
func delegate(sub string) error {
	c := proc.Command("bash", bashScript(), sub)
	c.Env = append(os.Environ(), "STRAW_NO_BIN=1")
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	return c.Run()
}

func open(item string) error {
	if item == "tools" {
		cli.RunTools("straw", nil)
		return nil
	}
	return delegate(item)
}

func home() int {
	d, err := data.Load(data.DefaultPath())
	if err != nil {
		fmt.Fprintln(os.Stderr, "straw:", err)
		return 1
	}
	env := data.DetectEnv(os.Getenv, os.ReadFile)
	if !cli.IsTTY() {
		return simple(d, env.Name, false)
	}
	if os.Getenv("STRAW_UI_SIMPLE") == "1" {
		return simple(d, env.Name, true)
	}
	th := ui.Theme{Color: os.Getenv("NO_COLOR") == "", Plain: os.Getenv("STRAW_PLAIN") == "1"}
	return ui.RunHome(d, env.Name, th, open)
}

// simple lista os itens numerados; só lê a escolha se interactive.
func simple(d *data.Data, env string, interactive bool) int {
	in := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println(d.M("menu_header", env))
		for i, it := range ui.HomeItems {
			fmt.Printf("%d) %s\n", i+1, d.M(it.Key))
		}
		if !interactive || !in.Scan() {
			return 0
		}
		n, err := strconv.Atoi(strings.TrimSpace(in.Text()))
		if err != nil || n < 1 || n > len(ui.HomeItems) || ui.HomeItems[n-1].ID == "quit" {
			return 0
		}
		if err := open(ui.HomeItems[n-1].ID); err != nil {
			fmt.Fprintln(os.Stderr, "straw:", err)
		}
	}
}
