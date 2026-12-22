package ui

// moreItems são as linhas da aba Mais: o ID é uma aba, uma tela ou algo aberto fora.
var moreItems = []struct{ id, icon, title, desc string }{
	{"tools", "🔨", "title_tools", "cmd_hint"},
	{"doctor", "🐧", "more_doctor", "cmd_doctor"},
	{"profiles", "🎭", "menu_profiles", "cmd_profiles"},
	{"scripts", "📜", "menu_scripts", "cmd_scripts"},
	{"addons", "🧩", "title_addons", "cmd_store"},
	{"config-bash", "🔧", "more_config", "cmd_config"},
	{"menu", "💬", "more_menu", "more_menu_desc"},
	{"about", "💬", "menu_about", "cmd_version"},
}

func (a *App) chooseMore(i int) Action {
	a.cursorAt = i
	return a.activate(moreItems[i].id)
}

// viewMore monta a aba; top é a linha da tela onde ela começa.
func (a *App) viewMore(top int) []string {
	labels := make([]string, len(moreItems))
	for i, it := range moreItems {
		labels[i] = it.icon + " " + a.D.M(it.title) + "\n" + a.D.M(it.desc)
	}
	return a.listView(top, "", labels, a.cursorAt)
}
