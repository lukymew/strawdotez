package ui

import "strconv"

// moreItems são as linhas da aba Mais, na ordem do protótipo (só o que existe): o ID é
// uma aba, uma tela ou algo aberto fora. ask: muda arquivos, pede um segundo toque.
var moreItems = []struct {
	id, icon, title, desc string
	ask                   bool
}{
	{"tools", "🛠", "title_tools", "cmd_hint", false},
	{"doctor", "🐧", "more_doctor", "cmd_doctor", false},
	{"update", "🔄", "menu_update", "cmd_update", true},
	{"scripts", "📜", "menu_scripts", "cmd_scripts", false},
	{"ssh", "🔑", "more_ssh", "more_ssh_desc", false},
	{"my-github", "🐙", "more_hub", "more_hub_desc", false},
	{"addons", "🧩", "title_addons", "cmd_store", false},
	{"config-bash", "🔧", "more_config", "cmd_config", false},
	{"menu", "💬", "more_menu", "more_menu_desc", false},
	{"tour", "❓", "more_tour", "more_tour_desc", false},
	{"about", "💬", "menu_about", "cmd_version", false},
	{"uninstall", "🗑", "more_uninstall", "more_uninstall_desc", false},
}

func (a *App) chooseMore(i int) Action {
	a.cursorAt = i
	it := moreItems[i]
	if it.ask && a.confirm != it.id {
		a.confirm = it.id
		return ActNone
	}
	a.confirm = ""
	return a.activate(it.id)
}

// viewMore monta a aba: uma caixa por item, com a seta de "abrir" à direita.
func (a *App) viewMore(top int) []string {
	p := &page{}
	for i, it := range moreItems {
		title := a.D.M(it.title)
		desc := a.D.M(it.desc)
		if a.confirm == it.id {
			desc = a.D.M("confirm", title)
		}
		name := fill(a.Th.label(it.icon+" "+title), a.W-8) + " ›"
		if a.H < 16 {
			a.card(p, "item:"+strconv.Itoa(i), i == a.cursorAt, name)
			continue
		}
		a.card(p, "item:"+strconv.Itoa(i), i == a.cursorAt, name, desc)
	}
	return a.window(p, top)
}
