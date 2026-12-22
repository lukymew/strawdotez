package ui

import (
	"regexp"
	"strings"

	"github.com/lukymew/strawdotez/internal/tools"
)

// hasFooter: toda aba fora o Início tem Voltar e Sair embaixo (a lista de ferramentas
// já tem os seus).
func (a *App) hasFooter() bool { return a.Tab != 0 && !a.inTools() }

func (a *App) addFooter(lines []string) []string {
	line, x := " ", 1
	for _, b := range []struct{ id, key, color string }{{"home", "ui_back", "36"}, {"quit", "quit_btn", "31"}} {
		label := "[ " + a.D.M(b.key) + " ]"
		a.zones = append(a.zones, zone{x, x + cells(label), len(lines), b.id})
		if b.id != "home" {
			line += "  "
		}
		line += a.Th.c(b.color, label)
		x += cells(label) + 2
	}
	return append(lines, line)
}

// bottom é a primeira linha depois da área do conteúdo.
func (a *App) bottom() int {
	if a.hasFooter() {
		return a.H - 1
	}
	return a.H
}

// View monta a tela inteira: abas, linha e o conteúdo da aba.
func (a *App) View() string {
	a.zones = a.zones[:0]
	var lines []string
	if a.top() > 0 {
		lines = a.tabBar()
	}
	switch {
	case a.inTools():
		lines = append(lines, a.viewTools()...)
	case a.Tab == 0:
		lines = append(lines, a.viewHome(len(lines))...)
	case a.ID() == "tools" && !a.cmd.addons:
		lines = append(lines, a.viewCommands(len(lines))...)
	case a.ID() == "more":
		lines = append(lines, a.viewMore(len(lines))...)
	case a.ID() == "backup" && a.Backups != nil:
		lines = append(lines, a.viewBackup(len(lines))...)
	case a.hasCatalog():
		lines = append(lines, a.viewCatalog(len(lines))...)
	case a.ID() == "config" && a.Config != nil:
		title := ""
		if a.cfg.key != "" {
			title = a.D.M("cfg_" + a.cfg.key)
		}
		lines = append(lines, a.listView(len(lines), title, a.configItems(), a.cfg.cursor)...)
	default:
		label := "[ " + a.D.M("open_btn") + " ]"
		a.zones = append(a.zones, zone{1, 1 + cells(label), len(lines) + 1, a.ID()})
		lines = append(lines, "", " "+a.Th.c("1;33", label))
	}
	if a.Tab == 0 && a.statusBar() {
		for len(lines) < a.H-2 {
			lines = append(lines, "")
		}
		lines = append(lines[:a.H-2], a.viewStatus()...)
	}
	if a.hasFooter() {
		for len(lines) < a.H-1 {
			lines = append(lines, "")
		}
		lines = a.addFooter(lines[:max(a.H-1, 0)])
	}
	for len(lines) < a.H {
		lines = append(lines, "")
	}
	// nunca passar da altura: a tela rolaria e o toque cairia no lugar errado
	lines = lines[:max(a.H, 1)]
	for i := range lines {
		lines[i] = a.Th.paint(lines[i], a.W)
	}
	return strings.Join(lines, "\n")
}

// viewTools mostra a lista e, em tela larga, o detalhe do item ao lado.
func (a *App) viewTools() []string {
	left := strings.Split(View(a.Tools, a.D, a.Th), "\n")
	if !a.wide() {
		return left
	}
	w := a.W - a.toolsWidth() - 3
	var right []string
	if vis := a.Tools.Visible(); a.Tools.Cursor < len(vis) {
		e := vis[a.Tools.Cursor]
		right = []string{"", a.Th.c("1;36", clip(e.Pkg, w)), clip(a.Th.label(e.Label()), w), "",
			a.Th.c("2", clip(detailState(a.Tools, e), w))}
	}
	for len(right) < len(left) { // o divisor vai até o fim
		right = append(right, "")
	}
	for i := range right {
		right[i] = "│ " + right[i]
	}
	return columns(left, right, a.toolsWidth())
}

func detailState(m *Model, e tools.Entry) string {
	switch {
	case m.Installed[e.Pkg]:
		return "✔ " + e.Module
	case m.Marked[e.Pkg]:
		return "● " + e.Module
	}
	return e.Module
}

var ansi = regexp.MustCompile("\x1b\\[[0-9;]*m")

// columns junta duas colunas; a da esquerda é completada até a largura w.
func columns(left, right []string, w int) []string {
	var out []string
	for i := 0; i < len(left) || i < len(right); i++ {
		l := ""
		if i < len(left) {
			l = left[i]
		}
		if i < len(right) {
			pad := w - cells(ansi.ReplaceAllString(l, ""))
			if pad < 0 {
				pad = 0
			}
			l += strings.Repeat(" ", pad) + right[i]
		}
		out = append(out, l)
	}
	return out
}
