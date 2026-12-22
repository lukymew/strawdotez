package ui

import "strings"

// Em cima de cada aba, "← Voltar" e o título; embaixo, a barra de estado com Sair.

var screenKeys = map[string]string{
	"status": "title_status", "managed": "title_managed", "source": "title_source",
	"store": "title_store", "sync": "title_sync", "tools": "title_tools", "config": "title_config",
	"backup": "title_backup", "more": "title_more",
	"profiles": "menu_profiles", "scripts": "menu_scripts", "addons": "title_addons",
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

// footerLines ocupa as últimas linhas: separação (se couber) e estado com Sair.
func (a *App) footerLines(y int) []string {
	quit := "[ " + a.D.M("quit_btn") + " ]"
	x := a.W - cells(quit) - 1
	a.zones = append(a.zones, zone{x, x + cells(quit), y, "quit"})
	if !a.hasHead() { // sem a linha do título, o Voltar fica aqui
		back := "← " + a.D.M("ui_back")
		a.zones = append(a.zones, zone{1, 1 + cells(back), y, "back"})
		return []string{" " + a.Th.c("36", back) + strings.Repeat(" ", max(x-1-cells(back), 1)) + a.Th.c("31", quit)}
	}
	state := fill(a.Th.label(a.statusText()), max(x-2, 0))
	return []string{" " + a.Th.c("2", state) + " " + a.Th.c("31", quit)}
}

func (a *App) footerHeight() int {
	switch {
	case !a.hasFooter():
		return 0
	case a.H >= 16:
		return 2
	}
	return 1
}

func (a *App) statusText() string {
	s := a.Info.Env
	if a.Config != nil && a.Info.Env == "Termux" {
		s += " · " + a.setting("shell")
	}
	return "📱 " + s
}
