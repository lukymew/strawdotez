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
	if a.sub == "profiles" && a.ID() == "store" && a.Tools != nil { // os Perfis são um segmento da Loja
		a.segments(p)
	}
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
