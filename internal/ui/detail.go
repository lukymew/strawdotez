package ui

import "strings"

// O detalhe de um arquivo: conteúdo ou diferenças.

// viewDetail mostra o conteúdo ou as diferenças de um arquivo.
func (a *App) viewDetail(p *page) {
	a.hint(p, a.files.open)
	a.keepButtons(p)
	for i, l := range a.files.text {
		color := "37"
		switch {
		case strings.HasPrefix(l, "+"):
			color = "32"
		case strings.HasPrefix(l, "-"):
			color = "31"
		case strings.HasPrefix(l, "@@"):
			color = "36"
		}
		p.add(block{lines: []string{" " + a.Th.c(color, clip(l, a.W-2))}, focus: !a.splitFiles() && i == a.files.cursor})
	}
}

// showText abre o detalhe; texto de fora não pode trazer comandos para o terminal.
func (a *App) showText(title string, text string, err error) {
	if err != nil {
		text = err.Error()
	}
	text = strings.Map(func(r rune) rune {
		switch {
		case r == '\t':
			return ' '
		case r != '\n' && (r < 32 || r >= 127 && r < 160):
			return -1
		}
		return r
	}, text)
	a.files.open, a.files.text = title, strings.Split(strings.TrimRight(text, "\n"), "\n")
	a.files.peek = 0
	if !a.splitFiles() {
		a.files.cursor, a.scroll, a.free = 0, 0, false
	}
}
