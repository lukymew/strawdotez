package ui

// moreItems são as linhas da aba Mais: o ID vai para quem abre fora do menu.
var moreItems = []struct{ id, title string }{
	{"doctor", "more_doctor"},
	{"about", "menu_about"},
	{"config-bash", "more_config"},
	{"menu", "more_menu"},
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
	labels := make([]string, len(moreItems))
	for i, it := range moreItems {
		labels[i] = a.D.M(it.title)
	}
	// o aparelho aparece em cima quando sobra altura
	var lines []string
	if a.bottom()-top >= len(moreItems)+2 {
		lines = []string{" " + a.deviceRows(a.W - 2)[0], ""}
	}
	return append(lines, a.listView(top+len(lines), "", labels, a.more)...)
}
