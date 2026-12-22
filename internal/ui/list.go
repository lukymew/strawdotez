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

// joinedView é a lista da Config: caixas unidas, com uma divisória entre os itens e
// uma linha de folga em cima e embaixo do texto. Em tela baixa, vira a lista comum.
func (a *App) joinedView(top int, msg string, labels []string, cursor int) []string {
	if a.H < 16 {
		return a.listView(top, msg, labels, cursor)
	}
	p := &page{}
	for _, l := range wrap(msg, a.W-2) {
		p.text(" " + a.Th.c("33", l))
	}
	w := a.W - 2
	color := func(on bool) string {
		if on {
			return "36"
		}
		return "90"
	}
	edge := func(left, right string, on bool) string {
		return " " + a.Th.c(color(on), left+strings.Repeat("─", w-2)+right)
	}
	for i, label := range labels {
		on := i == cursor
		side := a.Th.c(color(on), "│")
		row := func(code, s string) string {
			return " " + side + " " + a.Th.c(code, fill(a.Th.label(s), w-4)) + " " + side
		}
		b := block{focus: on}
		if i == 0 {
			b.lines = []string{edge("╭", "╮", on)}
		} else {
			b.lines = []string{edge("├", "┤", on || i-1 == cursor)}
		}
		b.lines = append(b.lines, row("2", ""))
		for n, part := range strings.Split(label, "\n") {
			code := "2"
			if n == 0 && on {
				code = "1;36"
			} else if n == 0 {
				code = "37"
			}
			b.lines = append(b.lines, row(code, part))
		}
		b.lines = append(b.lines, row("2", ""))
		if i == len(labels)-1 {
			b.lines = append(b.lines, edge("╰", "╯", on))
		}
		for y := range b.lines {
			b.zones = append(b.zones, zone{1, 1 + w, y, "item:" + strconv.Itoa(i)})
		}
		p.add(b)
	}
	return a.window(p, top)
}
