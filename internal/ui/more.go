package ui

import "strconv"

// moreItems são as linhas da aba Mais: o ID vai para quem abre fora do menu.
var moreItems = []struct{ id, title, sub string }{
	{"doctor", "more_doctor", "more_doctor_sub"},
	{"about", "menu_about", "more_about_sub"},
	{"config-bash", "more_config", "more_config_sub"},
	{"menu", "more_menu", "more_menu_sub"},
}

func (a *App) chooseMore(i int) Action {
	a.more = i
	return a.activate(moreItems[i].id)
}

func (a *App) updateMore(k Key) Action {
	switch k.Kind {
	case KUp, KWheelUp:
		a.more = max(a.more-1, 0)
	case KDown, KTab, KWheelDown:
		a.more = min(a.more+1, len(moreItems)-1)
	case KEnter, KSpace:
		return a.chooseMore(a.more)
	}
	return ActNone
}

// viewMore monta a aba; top é a linha da tela onde ela começa.
func (a *App) viewMore(top int) []string {
	room, w := a.bottom()-top, a.W-2
	if w < 24 || room < 4*len(moreItems) { // sem altura para os cartões: lista simples
		labels := make([]string, len(moreItems))
		for i, it := range moreItems {
			labels[i] = a.D.M(it.title)
		}
		return a.listView(top, "", labels, a.more)
	}
	var lines []string
	if rows := a.deviceRows(w - 4); room >= 4*len(moreItems)+len(rows)+2 {
		lines = prefix(a.Th.frameBox(w, a.D.M("home_device"), "90", rows))
	}
	for i, it := range moreItems {
		border, text := "90", "37"
		if i == a.more {
			border, text = "1;33", "7"
		}
		for j := range 4 {
			a.zones = append(a.zones, zone{1, 1 + w, top + len(lines) + j, "item:" + strconv.Itoa(i)})
		}
		title := fill(a.Th.label(a.D.M(it.title)), w-6) + " ›"
		lines = append(lines, prefix(a.Th.box(w, "", border, text, title, a.D.M(it.sub)))...)
	}
	return lines
}
