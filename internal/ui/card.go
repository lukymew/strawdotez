package ui

import "strings"

// Peças visuais do protótipo: caixas com borda arredondada e título.

// rule marca uma linha de separação; View a desenha na largura da tela.
const rule = "\x00"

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
// border é a cor da borda; text, a da primeira linha (as demais ficam apagadas).
func (t Theme) box(w int, title, border, text string, lines ...string) []string {
	body := make([]string, len(lines))
	for i, l := range lines {
		color := text
		if i > 0 {
			color = "2"
		}
		body[i] = t.c(color, fill(l, w-4))
	}
	return t.frameBox(w, title, border, body)
}

// frameBox põe a borda em linhas já prontas, cada uma com w-4 colunas.
func (t Theme) frameBox(w int, title, border string, body []string) []string {
	head := t.c(border, "╭"+strings.Repeat("─", w-2)+"╮")
	if title != "" {
		title = clip(strings.ToUpper(title), w-6)
		head = t.c(border, "╭─") + t.c("36", " "+title+" ") + t.c(border, strings.Repeat("─", max(w-5-cells(title), 0))+"╮")
	}
	out := []string{head}
	for _, l := range body {
		out = append(out, t.c(border, "│")+" "+l+" "+t.c(border, "│"))
	}
	return append(out, t.c(border, "╰"+strings.Repeat("─", w-2)+"╯"))
}

// bubble é a caixa das abas: sem folga dos lados, para o nome caber. body tem w-2 colunas.
func (t Theme) bubble(w int, border string, body []string) []string {
	out := []string{t.c(border, "╭"+strings.Repeat("─", w-2)+"╮")}
	for _, l := range body {
		out = append(out, t.c(border, "│")+l+t.c(border, "│"))
	}
	return append(out, t.c(border, "╰"+strings.Repeat("─", w-2)+"╯"))
}

// pair é uma linha "nome ........ valor" de w colunas.
func (t Theme) pair(w int, name, value string) string {
	name = clip(name, w)
	value = clip(value, max(w-cells(name)-1, 0))
	return t.c("2", name) + strings.Repeat(" ", max(w-cells(name)-cells(value), 0)) + t.c("37", value)
}
