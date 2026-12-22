package ui

import "strings"

// A "casinha": uma borda em volta do menu inteiro, com as linhas de separação
// encostando nela, como no protótipo. Só quando a tela tem folga.

// rule marca uma linha de separação; View a desenha na largura certa.
const rule = "\x00"

func padFor(w, h int) int {
	if w >= 44 && h >= 24 {
		return 1
	}
	return 0
}

// frameLines desenha as separações e, se couber, a borda. W é a largura de dentro.
func (a *App) frameLines(lines []string) []string {
	line := strings.Repeat("─", a.W)
	for i, l := range lines {
		switch {
		case l == rule && a.pad == 1:
			lines[i] = a.Th.c("90", "├"+line+"┤")
		case l == rule:
			lines[i] = a.Th.c("90", line)
		case a.pad == 1:
			lines[i] = a.Th.c("90", "│") + l + strings.Repeat(" ", max(a.W-cells(plain(l)), 0)) + a.Th.c("90", "│")
		}
	}
	if a.pad == 0 {
		return lines
	}
	for i := range a.zones {
		a.zones[i].x0, a.zones[i].x1, a.zones[i].y = a.zones[i].x0+1, a.zones[i].x1+1, a.zones[i].y+1
	}
	out := append([]string{a.Th.c("90", "╭"+line+"╮")}, lines...)
	return append(out, a.Th.c("90", "╰"+line+"╯"))
}
