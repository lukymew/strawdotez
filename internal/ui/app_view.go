package ui

import (
	"strings"
)

// bottom é a primeira linha depois da área do conteúdo.
func (a *App) bottom() int { return a.H - a.footerHeight() }

// View monta a tela inteira: abas, título, o conteúdo da aba e a barra de baixo.
func (a *App) View() string {
	a.zones = a.zones[:0]
	var lines []string
	if a.tourStep > 0 {
		lines = a.viewTour()
		for len(lines) < a.H {
			lines = append(lines, "")
		}
		for i, l := range lines {
			lines[i] = a.Th.paint(l, a.W)
		}
		return strings.Join(lines[:max(a.H, 1)], "\n")
	}
	if a.top() > 0 {
		lines = a.tabBar()
	}
	compact := a.compactStore()
	if a.hasHead() && !compact {
		lines = append(lines, a.headLines(len(lines))...)
	}
	switch {
	case compact:
		a.Tools.W, a.Tools.H = a.W, a.bodyHeight()
		lines = append(lines, strings.Split(View(a.Tools, a.D, a.Th), "\n")...)
	case a.Tab == 0:
		lines = append(lines, a.viewHome(len(lines))...)
	case a.sub == "uninstall":
		lines = append(lines, a.viewUninstall(len(lines))...)
	case a.hasCatalog():
		lines = append(lines, a.viewCatalog(len(lines))...)
	case a.inTools():
		lines = append(lines, a.viewStore(len(lines))...)
	case a.ID() == "tools":
		lines = append(lines, a.viewCommands(len(lines))...)
	case a.ID() == "more":
		lines = append(lines, a.viewMore(len(lines))...)
	case a.ID() == "backup" && a.Backups != nil:
		lines = append(lines, a.viewBackup(len(lines))...)
	case a.ID() == "config" && a.Config != nil:
		lines = append(lines, a.narrow(configWidth, a.viewConfig, len(lines))...)
	case isFiles(a.ID()):
		lines = append(lines, a.viewFiles(len(lines))...)
	default:
		label := "[ " + a.D.M("open_btn") + " ]"
		a.zones = append(a.zones, zone{1, 1 + cells(label), len(lines) + 1, a.ID()})
		lines = append(lines, "", " "+a.Th.c("1;33", label))
	}
	if a.Tab == 0 && a.statusBar() {
		for len(lines) < a.H-1 {
			lines = append(lines, "")
		}
		lines = append(lines[:a.H-1], a.viewStatus())
	}
	if a.hasFooter() && !compact {
		end := max(a.bottom(), 0)
		for len(lines) < end {
			lines = append(lines, "")
		}
		lines = lines[:end]
		if a.hintHeight() > 0 {
			lines = append(lines, a.hintLine(len(lines)))
		}
		lines = append(lines, a.footerLines(len(lines))...)
	}
	if a.Tab == 0 && a.pending() { // no Início o Cancelar fica na última linha
		for len(lines) < a.H {
			lines = append(lines, "")
		}
		lines = append(lines[:a.H-1], a.hintLine(a.H-1))
		kept := a.zones[:0] // o que foi coberto não recebe mais toque
		for _, z := range a.zones {
			if z.y != a.H-1 || z.id == "cancelpending" {
				kept = append(kept, z)
			}
		}
		a.zones = kept
	}
	for len(lines) < a.H {
		lines = append(lines, "")
	}
	// nunca passar da altura: a tela rolaria e o toque cairia no lugar errado
	lines = lines[:max(a.H, 1)]
	for i, l := range lines {
		if l == rule {
			l = a.Th.c("90", strings.Repeat("─", a.W))
		}
		lines[i] = a.Th.paint(l, a.W)
	}
	return strings.Join(lines, "\n")
}

// narrow desenha a tela numa coluna de até width colunas, no meio: numa tela larga
// (tablet) as caixas não se esticam de ponta a ponta.
func (a *App) narrow(width int, view func(int) []string, top int) []string {
	full := a.W
	if full <= width {
		return view(top)
	}
	first, margin := len(a.zones), (full-width)/2
	a.W = width
	lines := view(top)
	a.W = full
	for i := first; i < len(a.zones); i++ {
		a.zones[i].x0 += margin
		a.zones[i].x1 += margin
	}
	for i, l := range lines {
		lines[i] = strings.Repeat(" ", margin) + l
	}
	return lines
}

// columns junta duas colunas; a da esquerda é completada até a largura w.
func columns(left, right []string, w int) []string {
	var out []string
	for i := 0; i < len(left) || i < len(right); i++ {
		l := ""
		if i < len(left) {
			l = left[i]
		}
		if i < len(right) {
			pad := w - shown(l)
			if pad < 0 {
				pad = 0
			}
			l += strings.Repeat(" ", pad) + right[i]
		}
		out = append(out, l)
	}
	return out
}
