package ui

import (
	"strconv"
	"strings"
)

// listView desenha uma mensagem e uma lista de itens em caixas. Cada rótulo pode ter
// uma descrição depois de "\n". Os toques voltam como "item:N". Em tela baixa, cada
// item vira uma linha só.
func (a *App) listView(top int, msg string, labels []string, cursor int) []string {
	p := &page{}
	for _, l := range wrap(msg, a.W-2) {
		p.text(" " + a.Th.c("33", l))
	}
	for i, label := range labels {
		id := "item:" + strconv.Itoa(i)
		parts := strings.Split(label, "\n")
		if a.H >= 16 {
			a.card(p, id, i == cursor, parts...)
			continue
		}
		s := " " + clip(a.Th.label(parts[0]), a.W-3) + " "
		b := block{zones: []zone{{1, 1 + cells(s), 0, id}}, focus: i == cursor}
		if i == cursor {
			s = a.Th.c("7", s)
		}
		b.lines = []string{" " + s}
		p.add(b)
	}
	return a.window(p, top)
}

// openList é a lista da Config: sem caixas, cada item é uma faixa de três linhas, uma
// colada na outra (fundo alternado), e o escolhido com o fundo forte. Embaixo fica um botão Enter fixo, para escolher sem
// subir o dedo. Em tela baixa, vira a lista comum.
func (a *App) openList(top int, msg string, labels []string, cursor int) []string {
	if a.H < 16 {
		return a.listView(top, msg, labels, cursor)
	}
	p := &page{}
	for _, l := range wrap(msg, a.W-2) {
		p.text(" " + a.Th.c("33", l))
	}
	for i, label := range labels {
		text := " " + clip(a.Th.label(label), a.W-4)
		if i != cursor {
			text = a.Th.c("37", text)
		}
		b := block{focus: i == cursor}
		for _, l := range []string{"", text, ""} {
			switch {
			case i == cursor:
				l = a.Th.c("7", fill(plain(l), a.W-2))
			case i%2 == 1:
				l = a.Th.bar(l, a.W-2)
			}
			b.lines = append(b.lines, " "+l)
		}
		for y := range b.lines {
			b.zones = append(b.zones, zone{1, a.W - 1, y, "item:" + strconv.Itoa(i)})
		}
		p.add(b)
	}
	const button = 3
	a.reserve = button
	lines := a.window(p, top)
	a.reserve = 0
	for len(lines) < a.bottom()-button-top {
		lines = append(lines, "")
	}
	y, w := top+len(lines), a.W-2
	for n := range button {
		a.zones = append(a.zones, zone{1, 1 + w, y + n, "enter"})
	}
	return append(lines, prefix(a.Th.box(w, "", "36", "1;36", center("⏎ Enter", w-4)))...)
}
