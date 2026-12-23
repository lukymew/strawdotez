package ui

// swipeAreas são as abas em que dá para escolher o que o arrastar faz, com o nome de cada uma.
var swipeAreas = []struct{ id, key string }{
	{"store", "tab_store"}, {"more", "tab_more"}, {"config", "tab_config"},
	{"backup", "tab_backup"}, {"tools", "tab_tools"}, {"files", "cfg_swipe_files"},
}

// swipeArea é a escolha que vale na tela atual.
func (a *App) swipeArea() string {
	if isFiles(a.ID()) { // Status, Ger., Fonte e Sync andam juntas
		return "files"
	}
	return a.ID()
}

// swipeGroup são os botões da Config, um por aba.
func (a *App) swipeGroup() cfgGroup {
	g := cfgGroup{id: "swipe", title: "👆 " + a.D.M("cfg_group_swipe")}
	for _, area := range swipeAreas {
		mode := a.D.M("cfg_swipe_select")
		if a.SwipeScroll[area.id] {
			mode = a.D.M("cfg_swipe_scroll")
		}
		g.cells = append(g.cells, cfgCell{"swipe:" + area.id, a.D.M(area.key) + ": " + mode, "37"})
	}
	return g
}

// toggleSwipe troca o modo de uma aba; vale na hora.
func (a *App) toggleSwipe(area string) {
	if a.SetSwipeScroll == nil {
		return
	}
	next := map[string]bool{}
	for id, on := range a.SwipeScroll {
		next[id] = on
	}
	next[area] = !next[area]
	if a.SetSwipeScroll(next) == nil {
		a.SwipeScroll = next
	}
}
