package ui

import "strings"

// O detalhe de um arquivo: conteúdo ou diferenças.

// viewDetail mostra o conteúdo ou as diferenças de um arquivo, dentro de uma caixa.
func (a *App) viewDetail(p *page) {
	a.keepButtons(p)
	p.text(a.boxTop(a.files.open))
	for i, lines := range a.codeLines(a.files.text, a.codeWidth()) {
		var boxed []string
		for _, l := range lines {
			boxed = append(boxed, a.boxLine(l))
		}
		p.add(block{lines: boxed, focus: i == a.files.cursor})
	}
	p.text(a.boxBottom())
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
