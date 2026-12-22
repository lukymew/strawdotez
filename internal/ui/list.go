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

// openList é a lista da Config: sem caixas, um item por linha, sem espaço entre eles,
// e o escolhido com o fundo forte. Embaixo fica um botão Enter fixo, para escolher sem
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
		if i == cursor {
			text = a.Th.c("7", fill(plain(text), a.W-2))
		}
		p.add(block{
			lines: []string{" " + text},
			zones: []zone{{1, a.W - 1, 0, "item:" + strconv.Itoa(i)}},
			focus: i == cursor,
		})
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
