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
