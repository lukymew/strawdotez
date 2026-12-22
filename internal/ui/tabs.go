package ui

import (
	"strings"
)

type appTab struct {
	ID, Key string
}

// appTabs são as abas do menu, na ordem do protótipo.
var appTabs = []appTab{
	{"home", "tab_home"}, {"status", "tab_status"}, {"managed", "tab_managed"}, {"source", "tab_source"},
	{"store", "tab_store"}, {"sync", "tab_sync"}, {"tools", "tab_tools"}, {"config", "tab_config"},
	{"backup", "tab_backup"}, {"more", "tab_more"},
}

var tabIcons = map[string]string{"home": "🏠", "status": "◉", "managed": "📁", "source": "▦",
	"store": "📦", "sync": "🔄", "tools": "🔨", "config": "🔧", "backup": "💾", "more": "…"}

// tallTabs: abas com ícone em cima do nome.
func (a *App) tallTabs() bool { return !a.Th.Plain && a.boxedTabs() && a.H >= 30 }

// barRows distribui as abas em linhas: blocos iguais quando a largura deixa.
func (a *App) barRows() [][]int {
	if cw := a.cellWidth(); cw > 0 {
		var rows [][]int
		for i := range appTabs {
			if i%(a.W/cw) == 0 {
				rows = append(rows, nil)
			}
			rows[len(rows)-1] = append(rows[len(rows)-1], i)
		}
		return rows
	}
	var rows [][]int
	var row []int
	used := 0
	for i, t := range appTabs {
		n := cells(a.D.M(t.Key)) + 3
		if len(row) > 0 && used+n > a.W {
			rows, row, used = append(rows, row), nil, 0
		}
		row = append(row, i)
		used += n
	}
	return append(rows, row)
}

// cellWidth é a largura de cada bloco (8 ou 4 por linha); 0 se não couber.
func (a *App) cellWidth() int {
	longest := 0
	for _, t := range appTabs {
		longest = max(longest, cells(a.D.M(t.Key)))
	}
	for _, n := range []int{len(appTabs), len(appTabs) / 2} {
		if cw := a.W / n; cw >= longest+2 {
			return cw
		}
	}
	return 0
}

// boxedTabs: abas em blocos. Com duas linhas de abas pedem 18 de altura; com uma só, 12.
func (a *App) boxedTabs() bool {
	cw := a.cellWidth()
	return cw > 0 && (a.H >= 18 || a.H >= 12 && a.W/cw >= len(appTabs))
}

// barHeight é quantas linhas as abas e o separador ocupam.
func (a *App) barHeight() int {
	rows := len(a.barRows())
	switch {
	case a.tallTabs():
		return 3*rows + 1
	case a.boxedTabs():
		return 2*rows + 1
	}
	return rows + 1
}

// tabBar desenha as abas e marca onde tocar.
func (a *App) tabBar() []string {
	var lines []string
	cw := a.cellWidth()
	for _, row := range a.barRows() {
		if a.boxedTabs() {
			boxes := make([]string, 2)
			if a.tallTabs() {
				boxes = make([]string, 3)
			}
			margin := max(a.W-(a.W/cw)*cw, 0) / 2
			for l := range boxes {
				boxes[l] = strings.Repeat(" ", margin)
			}
			for n, i := range row {
				sel, text := i == a.Tab, "2"
				if sel {
					text = "1;36"
				}
				var body []string
				if a.tallTabs() {
					body = append(body, a.Th.c(text, center(tabIcons[appTabs[i].ID], cw-1)))
				}
				body = append(body, a.Th.c(text, center(a.D.M(appTabs[i].Key), cw-1)))
				for l, s := range a.Th.bubble(cw, sel, body) {
					boxes[l] += s
					a.zones = append(a.zones, zone{margin + n*cw, margin + (n+1)*cw, len(lines) + l, appTabs[i].ID})
				}
			}
			lines = append(lines, boxes...)
			continue
		}
		line, x := "", 0
		for _, i := range row {
			label := " " + clip(a.D.M(appTabs[i].Key), a.W-3) + " "
			if cw > 0 {
				label = center(a.D.M(appTabs[i].Key), cw-1)
			}
			a.zones = append(a.zones, zone{x, x + cells(label), len(lines), appTabs[i].ID})
			x += cells(label) + 1
			if i == a.Tab {
				line += a.Th.c("7", label) + " "
			} else {
				line += a.Th.c("36", label) + " "
			}
		}
		lines = append(lines, line)
	}
	lines = append(lines, rule)
	return lines
}
