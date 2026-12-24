package ui

import (
	"slices"
	"strconv"
	"strings"
)

// activate abre uma aba, uma tela ou um botão pelo ID.
func (a *App) activate(id string) Action {
	if id == "quit" {
		return ActQuit
	}
	switch id {
	case "tour":
		a.openTour()
		return ActNone
	case "uninstall":
		if a.Uninstall != nil {
			a.openUninstall()
		}
		return ActNone
	case "profiles", "scripts", "addons":
		if a.Catalog != nil {
			if id == "profiles" && a.hasScreen("store") { // os Perfis moram na Loja
				a.show(tabIndex("store"))
			}
			a.open(id)
			return ActNone
		}
		if id == "addons" {
			a.Open = "store"
			return ActOpen
		}
	}
	if id == "tools" {
		a.show(tabIndex("more"))
		a.over, a.cursorAt, a.scroll = "tools", 0, 0
		return ActNone
	}
	for i, t := range appTabs {
		if t.ID == id && a.hasScreen(id) {
			a.show(i)
			return ActNone
		}
	}
	if id == "store" { // sem a lista em Go, abre a do terminal
		id = "tools"
	}
	a.Open = id
	return ActOpen
}

// hasScreen diz se a aba tem tela própria em Go (testes e terminais sem tudo).
func (a *App) hasScreen(id string) bool {
	switch id {
	case "store":
		return a.NewTools != nil
	case "backup":
		return a.Backups != nil
	case "config":
		return a.Config != nil
	}
	return true
}

// back volta um passo: fecha o que está aberto ou vai para o Início.
func (a *App) back() Action {
	switch {
	case a.hasCatalog() && a.cat.open > 0:
		a.closeItem()
	case a.sub != "":
		a.sub, a.scroll, a.free = "", 0, false
	case a.over != "":
		a.over, a.cursorAt, a.scroll, a.free = "", 0, 0, false
	case isFiles(a.ID()) && a.filesBack():
	case a.Tab != 0:
		a.show(0)
	case a.confirm != "": // cancela a confirmação
		a.confirm = ""
	default:
		return ActQuit
	}
	return ActNone
}

// tap trata o toque numa zona.
func (a *App) tap(id string) Action {
	switch id {
	case "cancelpending":
		a.cancelPending()
		return ActNone
	case "back":
		return a.back()
	case "quit":
		return ActQuit
	case "enter": // o botão fixo vale como a tecla Enter
		return a.Update(Key{Kind: KEnter})
	}
	if i, ok := homeID(id); ok {
		return a.pressHome(i)
	}
	if n, ok := strings.CutPrefix(id, "item:"); ok {
		i, _ := strconv.Atoi(n)
		switch {
		case a.hasCatalog():
			return a.chooseCatalog(i)
		case a.ID() == "tools":
			a.free = true // o toque não move a tela
			return a.chooseCommand(i)
		case a.ID() == "more":
			return a.chooseMore(i)
		}
		a.chooseBackup(i)
		return ActNone
	}
	if n, ok := strings.CutPrefix(id, "bkpfile:"); ok {
		i, _ := strconv.Atoi(n)
		a.tapRow(i)
		return ActNone
	}
	if tab, ok := strings.CutPrefix(id, "bkptab:"); ok {
		a.free = true
		a.showWhole(tab == "content")
		return ActNone
	}
	if n, ok := strings.CutPrefix(id, "cfg:bkp:"); ok {
		i, _ := strconv.Atoi(n)
		a.free = true
		a.chooseBackup(i)
		return ActNone
	}
	if n, ok := strings.CutPrefix(id, "cfg:rm:"); ok {
		i, _ := strconv.Atoi(n)
		return a.chooseUninstall(i)
	}
	if rest, ok := strings.CutPrefix(id, "cfg:"); ok {
		a.free = true // o toque não move a tela
		return a.configTap(rest)
	}
	switch {
	case isTab(id):
		return a.activate(id)
	case strings.HasPrefix(id, "seg:"): // os segmentos valem também na tela de Perfis
		return a.storeTap(id)
	case a.inTools():
		return a.storeTap(id)
	case isFiles(a.ID()):
		return a.filesTap(id)
	}
	return a.activate(id)
}

func tabIndex(id string) int {
	return slices.IndexFunc(appTabs, func(t appTab) bool { return t.ID == id })
}

func isTab(id string) bool {
	return slices.ContainsFunc(appTabs, func(t appTab) bool { return t.ID == id })
}

// Update aplica uma tecla ou um toque.
func (a *App) Update(k Key) Action {
	if a.tourStep > 0 && k.Kind != KNone {
		return a.updateTour(k)
	}
	if k.Kind != KNone {
		a.flash = "" // o aviso vale até a próxima tecla ou toque
	}
	switch k.Kind {
	case KNone:
		return ActNone
	case KCtrlC:
		return ActQuit
	case KLeft:
		a.show((a.Tab + len(appTabs) - 1) % len(appTabs))
		return ActNone
	case KRight:
		a.show((a.Tab + 1) % len(appTabs))
		return ActNone
	case KClick:
		for _, z := range a.zones {
			if k.Y == z.y && k.X >= z.x0 && k.X < z.x1 {
				return a.tap(z.id)
			}
		}
		if y := k.Y - a.top(); a.compactStore() && y >= 0 {
			k.Y = y
			return a.compactKey(k)
		}
		return ActNone
	case KWheelUp, KWheelDown:
		if a.ID() == "backup" && a.swipeFiles(k) {
			return ActNone
		}
		// onde há opções para escolher, o dedo leva o destaque junto, como no Início; o resto só rola
		selects := a.ID() == "config" || a.ID() == "backup" || a.ID() == "more" || a.inTools() || a.fileList() || a.ID() == "tools" && a.sub == "" || a.sub == "profiles"
		if !a.compactStore() && a.Tab != 0 && (a.SwipeScroll[a.swipeArea()] || !selects) { // o Início não rola
			step := 2
			if k.Kind == KWheelUp {
				step = -step
			}
			a.scroll, a.free, a.confirm = a.scroll+step, true, ""
			return ActNone
		}
	}
	a.free = false
	if a.compactStore() {
		return a.compactKey(k)
	}
	if k.Kind == KEsc {
		return a.back()
	}
	if a.inTools() {
		return a.storeKey(k)
	}
	if k.Kind == KRune && k.R == 'q' {
		return ActQuit
	}
	switch {
	case a.sub == "uninstall":
		return a.updateUninstall(k)
	case a.hasCatalog():
		return a.updateCatalog(k)
	case a.ID() == "tools":
		if k.Kind == KWheelUp || k.Kind == KWheelDown {
			a.swipe(&a.cursorAt, len(commands), k)
			return ActNone
		}
		return a.listKey(k, len(commands), a.chooseCommand)
	case a.ID() == "more":
		if k.Kind == KWheelUp || k.Kind == KWheelDown {
			a.confirm = ""
			a.swipe(&a.cursorAt, len(moreItems), k)
			return ActNone
		}
		return a.listKey(k, len(moreItems), a.chooseMore)
	case a.ID() == "backup" && a.Backups != nil:
		a.updateBackup(k)
		return ActNone
	case a.ID() == "config" && a.Config != nil:
		return a.updateConfig(k)
	case isFiles(a.ID()):
		return a.filesKey(k)
	case a.Tab != 0:
		return ActNone
	}
	switch k.Kind {
	case KUp, KWheelUp:
		a.Cursor, a.confirm = max(a.Cursor-1, 0), ""
	case KDown, KTab, KWheelDown:
		a.Cursor, a.confirm = min(a.Cursor+1, len(homeButtons)-1), ""
	case KEnter, KSpace:
		return a.pressHome(a.Cursor)
	}
	return ActNone
}

// listKey move o cursor numa lista de n itens.
func (a *App) listKey(k Key, n int, choose func(int) Action) Action {
	switch k.Kind {
	case KUp:
		a.cursorAt, a.confirm = max(a.cursorAt-1, 0), ""
	case KDown, KTab:
		a.cursorAt, a.confirm = min(a.cursorAt+1, n-1), ""
	case KEnter, KSpace:
		return choose(a.cursorAt)
	}
	return ActNone
}

// searchMode: com o teclado aberto os Pacotes escondem as abas e os segmentos, para
// a busca e as áreas ficarem no alto da tela.
func (a *App) searchMode() bool { return a.packages() && a.keyboardOpen() }

// compactStore: tela baixa demais (deitado com o teclado) vira a lista enxuta.
func (a *App) compactStore() bool { return a.packages() && a.H < 16 }

func (a *App) compactKey(k Key) Action {
	switch act := a.Tools.Update(k); act {
	case ActExit: // botão Sair
		return ActQuit
	case ActQuit: // Voltar ou Esc: volta ao Início
		a.show(0)
		return ActNone
	default:
		return act
	}
}
