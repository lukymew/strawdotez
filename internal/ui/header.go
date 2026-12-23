package ui

import (
	"strconv"
	"time"

	"github.com/lukymew/strawdotez/internal/proc"
)

import "strings"

// Em cima de cada aba, "← Voltar" e o título; embaixo, a barra de estado com Sair.

var screenKeys = map[string]string{
	"status": "title_status", "managed": "title_managed", "source": "title_source",
	"store": "title_store", "sync": "title_sync", "tools": "title_tools", "config": "title_config",
	"backup": "title_backup", "more": "title_more",
	"profiles": "menu_profiles", "scripts": "menu_scripts", "addons": "title_addons",
	"uninstall": "more_uninstall",
}

// screenName é o nome curto da tela, para a barra de cima.
func (a *App) screenName() string {
	if a.sub != "" {
		return a.sub
	}
	return a.ID()
}

// hasFooter: toda aba fora o Início tem a barra de baixo.
func (a *App) hasFooter() bool { return a.Tab != 0 }

// hasHead: com pouca altura o título cede lugar ao conteúdo.
func (a *App) hasHead() bool { return a.Tab != 0 && a.H >= 12 }

func (a *App) headLines(top int) []string {
	name := a.ID()
	if a.sub != "" {
		name = a.sub
	}
	back := "← " + a.D.M("ui_back")
	a.zones = append(a.zones, zone{1, 1 + cells(back), top, "back"})
	title := a.Th.label("🧭 " + a.D.M(screenKeys[name]))
	return []string{" " + a.Th.c("36", back) + "   " + a.Th.c("1;37", clip(title, a.W-cells(back)-5))}
}

// bar é uma barra de uma linha, como a de status do Neovim, mas discreta: só um
// fundo um pouco diferente da tela, sem linhas em volta.
func (t Theme) bar(line string, w int) string {
	if !t.Color {
		return line
	}
	code := t.Palette.bar
	if code == "" {
		code = "48;5;234"
	}
	bg := "\x1b[" + code + "m"
	pad := strings.Repeat(" ", max(w-shown(line), 0))
	return bg + strings.ReplaceAll(line, "\x1b[0m", "\x1b[0m"+bg) + pad + "\x1b[0m"
}

// footerLines é a última linha: estado e Sair.
func (a *App) footerLines(y int) []string {
	quit := "[ " + a.D.M("quit_btn") + " ]"
	x := a.W - cells(quit) - 1
	a.zones = append(a.zones, zone{x, x + cells(quit), y, "quit"})
	if !a.hasHead() { // sem a linha do título, o Voltar fica aqui
		back := "← " + a.D.M("ui_back")
		a.zones = append(a.zones, zone{1, 1 + cells(back), y, "back"})
		return []string{a.Th.bar(" "+a.Th.c("36", back)+strings.Repeat(" ", max(x-1-cells(back), 1))+a.Th.c("31", quit), a.W)}
	}
	state := fill(a.Th.label(a.statusText()), max(x-2, 0))
	return []string{a.Th.bar(" "+a.Th.c("2", state)+" "+a.Th.c("31", quit), a.W)}
}

func (a *App) footerHeight() int {
	if a.hasFooter() {
		return 1 + a.hintHeight()
	}
	return 0
}

func (a *App) statusText() string {
	s := a.Info.Env
	if a.Config != nil && a.Info.Env == "Termux" {
		s += " · " + a.setting("shell")
	}
	return "📱 " + s + a.indicators()
}

// indicators são a RAM do menu e o tempo que a aba levou para abrir. Só com a
// opção ligada, e só são lidos quando a tela é redesenhada.
func (a *App) indicators() string {
	if !a.Stats {
		return ""
	}
	out := ""
	if mb := proc.MemoryMB(); mb > 0 {
		out = " · " + strconv.Itoa(mb) + " MB"
	}
	if !a.opened.IsZero() {
		a.openTime, a.opened = time.Since(a.opened), time.Time{}
	}
	if ms := a.openTime.Milliseconds(); ms > 0 {
		out += " · " + strconv.FormatInt(ms, 10) + " ms"
	} else if a.openTime > 0 {
		out += " · <1 ms"
	}
	return out
}
