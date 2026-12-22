// Package cli tem os subcomandos compartilhados pelos binários straw e straw-ui.
package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/lukymew/strawdotez/internal/app"
	"github.com/lukymew/strawdotez/internal/data"
	"github.com/lukymew/strawdotez/internal/doctor"
	"github.com/lukymew/strawdotez/internal/pm"
	"github.com/lukymew/strawdotez/internal/tools"
	"github.com/lukymew/strawdotez/internal/ui"
)

// Run executa o subcomando. prog é o nome mostrado nas mensagens; home roda sem argumentos
// (nil mostra o uso).
func Run(prog, version string, args []string, home func() int) int {
	if len(args) == 0 {
		if home != nil {
			return home()
		}
		fmt.Fprintln(os.Stderr, "uso: "+prog+" doctor [--quick] | tools [busca]")
		return 2
	}
	switch args[0] {
	case "version":
		fmt.Println(version)
		return 0
	case "doctor":
		d, err := data.Load(data.DefaultPath())
		if err != nil {
			fmt.Fprintln(os.Stderr, prog+":", err)
			return 1
		}
		quick := len(args) > 1 && args[1] == "--quick"
		env := data.DetectEnv(os.Getenv, os.ReadFile)
		rs := doctor.Run(d, env, doctor.Real{}, !quick)
		color := os.Getenv("NO_COLOR") == "" && IsTTY()
		return doctor.Print(os.Stdout, d, rs, color)
	case "tools":
		return RunTools(prog, args[1:])
	}
	fmt.Fprintln(os.Stderr, prog+": comando desconhecido:", args[0])
	return 2
}

// IsTTY diz se a saída é um terminal.
func IsTTY() bool {
	fi, err := os.Stdout.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

// Plain diz se as telas devem ficar sem emojis (o padrão; liga-se em Config).
func Plain() bool {
	h, _ := os.UserHomeDir()
	return os.Getenv("STRAW_PLAIN") == "1" || !app.Emoji(h)
}

// Palette é o tema escolhido para as telas.
func Palette() ui.Palette {
	h, _ := os.UserHomeDir()
	return ui.PaletteByID(app.MenuTheme(h))
}

// Hooks liga a tela de ferramentas ao gerenciador de pacotes do ambiente.
func Hooks(env string) ui.Hooks {
	return ui.Hooks{
		Installed:    func(p string) bool { return pm.Installed(env, p) },
		InstalledAll: func(p []string) map[string]bool { return pm.InstalledSet(env, p) },
		Install:      func(p []string) error { return pm.Install(env, p) },
		Search: func(q string) []tools.Entry {
			var out []tools.Entry
			for _, f := range pm.Search(env, q) {
				out = append(out, tools.Entry{Pkg: f.Pkg, Module: "repo", Group: "repo", Tool: f.Desc})
			}
			return out
		},
	}
}

// RunTools lista, busca ou abre o navegador de ferramentas.
func RunTools(prog string, args []string) int {
	d, err := data.Load(data.DefaultPath())
	if err != nil {
		fmt.Fprintln(os.Stderr, prog+":", err)
		return 1
	}
	env := data.DetectEnv(os.Getenv, os.ReadFile)
	all := tools.Build(d, env.Key)
	plain := Plain()
	inst := func(p string) bool { return pm.Installed(env.Key, p) }
	show := func(q string) { tools.Render(os.Stdout, d, tools.Filter(all, q), plain, inst) }

	if len(args) > 0 {
		show(strings.Join(args, " "))
		return 0
	}
	if !IsTTY() {
		show("")
		return 0
	}
	if os.Getenv("STRAW_UI_SIMPLE") != "1" && env.Key != "" {
		th := ui.Theme{Color: os.Getenv("NO_COLOR") == "", Plain: plain, Palette: Palette()}
		return ui.Run(d, all, th, Hooks(env.Key))
	}
	show("")
	in := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("\n" + d.M("tools_prompt") + " ")
		if !in.Scan() {
			return 0
		}
		q := strings.TrimSpace(in.Text())
		if q == "q" {
			return 0
		}
		show(q)
	}
}
