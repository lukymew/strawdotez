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

// openList é a lista da Config: sem caixas, cada item com três linhas de altura para
// o dedo, e uma barra ao lado do escolhido. Em tela baixa, vira a lista comum.
func (a *App) openList(top int, msg string, labels []string, cursor int) []string {
	if a.H < 16 {
		return a.listView(top, msg, labels, cursor)
	}
	p := &page{}
	for _, l := range wrap(msg, a.W-2) {
		p.text(" " + a.Th.c("33", l))
	}
	for i, label := range labels {
		mark, color := " ", "37"
		if i == cursor {
			mark, color = a.Th.c("36", "▌"), "1;36"
		}
		side := " " + mark
		b := block{
			lines: []string{side, side + " " + a.Th.c(color, clip(a.Th.label(label), a.W-4)), side},
			focus: i == cursor,
		}
		for y := range b.lines {
			b.zones = append(b.zones, zone{1, a.W - 1, y, "item:" + strconv.Itoa(i)})
		}
		p.add(b)
	}
	return a.window(p, top)
}
