package ui

import "strings"

// Peças visuais do protótipo: caixas com borda arredondada e título.

// center centraliza s em w colunas.
func center(s string, w int) string {
	s = clip(s, w)
	left := max(w-cells(s), 0) / 2
	return strings.Repeat(" ", left) + s + strings.Repeat(" ", max(w-cells(s)-left, 0))
}

func fill(s string, w int) string {
	s = clip(s, w)
	return s + strings.Repeat(" ", max(w-cells(s), 0))
}

// box desenha linhas dentro de uma caixa de w colunas (w >= 6). As linhas não podem ter cor.
// border é a cor da borda; text, a das linhas (a primeira) e as demais ficam apagadas.
func (t Theme) box(w int, title, border, text string, lines ...string) []string {
	head := "╭" + strings.Repeat("─", w-2) + "╮"
	if title != "" {
		title = clip(strings.ToUpper(title), w-6)
		head = "╭─ " + title + " " + strings.Repeat("─", max(w-5-cells(title), 0)) + "╮"
	}
	out := []string{t.c(border, head)}
	for i, l := range lines {
		color := text
		if i > 0 {
			color = "2"
		}
		out = append(out, t.c(border, "│")+" "+t.c(color, fill(l, w-4))+" "+t.c(border, "│"))
	}
	return append(out, t.c(border, "╰"+strings.Repeat("─", w-2)+"╯"))
}
