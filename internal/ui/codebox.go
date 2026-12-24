package ui

import (
	"strconv"
	"strings"
)

// A caixa de código: todo arquivo aberto aparece dentro dela, no celular e no tablet.

// codeLines prepara o texto para caber em w colunas, com número e cores. Cada item é
// uma linha do arquivo, que pode ocupar mais de uma linha da tela.
func (a *App) codeLines(text []string, w int) [][]string {
	diff := isDiff(text)
	out := make([][]string, len(text))
	for i, l := range text {
		l = noWideEmoji(l)
		if diff { // as diferenças já têm a marca na frente: sem número
			out[i] = []string{a.codeLine(clip(l, w), true)}
			continue
		}
		width := cells(strconv.Itoa(i+1) + " ")
		for _, part := range numbered("", i+1, l, w) {
			r := []rune(part)
			n := min(width, len(r))
			out[i] = append(out[i], a.Th.c("90", string(r[:n]))+a.Th.highlight(string(r[n:])))
		}
	}
	return out
}

// codeWidth é quanto texto cabe na caixa: tira a margem e, de cada lado, borda e folga.
func (a *App) codeWidth() int { return a.W - 5 }

func (a *App) boxTop(title string) string {
	title = clip(title, a.W-7)
	return " " + a.Th.c("36", "╭─") + a.Th.c("1;36", " "+title+" ") +
		a.Th.c("36", strings.Repeat("─", max(a.W-6-cells(title), 0))+"╮")
}

func (a *App) boxLine(line string) string {
	edge := a.Th.c("36", "│")
	return " " + edge + " " + line + strings.Repeat(" ", max(a.codeWidth()-shown(line), 0)) + " " + edge
}

func (a *App) boxBottom() string {
	return " " + a.Th.c("36", "╰"+strings.Repeat("─", a.W-3)+"╯")
}
