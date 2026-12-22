package ui

import (
	"strconv"
	"strings"
)

// listView desenha uma mensagem e uma lista de itens tocáveis, rolando até o cursor.
// Os toques voltam como "item:N". top é a linha da tela onde a lista começa.
func (a *App) listView(top int, msg string, labels []string, cursor int) []string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(msg) {
		if line != "" && cells(line)+1+cells(word) > a.W-2 {
			lines = append(lines, " "+a.Th.c("33", line))
			line = ""
		}
		line = strings.TrimSpace(line + " " + word)
	}
	if line != "" {
		lines = append(lines, " "+a.Th.c("33", clip(line, a.W-2)))
	}
	rows := max(a.bottom()-top-len(lines), 1)
	if len(labels)*3 <= rows && a.W >= 20 { // cabem todas: cada uma na sua caixa
		for i, l := range labels {
			color, text := "90", "37"
			if i == cursor {
				color, text = "1;33", "7"
			}
			label := fill(a.Th.label(l), a.W-8) + " ›"
			for j := range 3 {
				a.zones = append(a.zones, zone{1, a.W - 1, top + len(lines) + j, "item:" + strconv.Itoa(i)})
			}
			lines = append(lines, prefix(a.Th.box(a.W-2, "", color, text, label))...)
		}
		return lines
	}
	for i := max(cursor-rows+1, 0); i < len(labels) && len(lines) < a.bottom()-top; i++ {
		label := " " + clip(a.Th.label(labels[i]), a.W-3) + " "
		a.zones = append(a.zones, zone{1, 1 + cells(label), top + len(lines), "item:" + strconv.Itoa(i)})
		if i == cursor {
			label = a.Th.c("7", label)
		}
		lines = append(lines, " "+label)
	}
	return lines
}
