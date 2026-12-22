package ui

import (
	"strconv"
	"strings"
)

// activate abre uma aba ou um botão pelo ID.
func (a *App) activate(id string) Action {
	if id == "quit" {
		return ActQuit
	}
	for i, t := range appTabs {
		if t.ID == id && (id == "home" || id == "more" || id == "tools" && a.NewTools != nil || id == "backup" && a.Backups != nil || id == "config" && a.Config != nil || a.hasCatalog(id) && t.ID == id) {
			a.show(i)
			return ActNone
		}
	}
	a.Open = id
	return ActOpen
}

// Update aplica uma tecla ou um toque.
func (a *App) Update(k Key) Action {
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
				if n, ok := strings.CutPrefix(z.id, "item:"); ok {
					i, _ := strconv.Atoi(n)
					if a.ID() == "more" {
						return a.chooseMore(i)
					}
					if a.ID() == "config" {
						return a.chooseConfig(i)
					}
					if a.hasCatalog(a.ID()) {
						return a.chooseCatalog(i)
					}
					a.chooseBackup(i)
					return ActNone
				}
				if i, ok := homeID(z.id); ok {
					return a.pressHome(i)
				}
				return a.activate(z.id)
			}
		}
		top := a.top()
		if !a.inTools() || k.Y < top || k.X >= a.toolsWidth() {
			return ActNone
		}
		k.Y -= top
	}
	if a.inTools() {
		act := a.Tools.Update(k)
		if a.Tools.Keyboard { // tocou na busca
			a.startTyping()
		}
		if act == ActExit { // botão Sair
			return ActQuit
		}
		if act == ActQuit { // Voltar ou Esc: volta ao Início
			a.show(0)
			return ActNone
		}
		return act
	}
	switch k.Kind {
	case KEsc:
		if a.hasCatalog(a.ID()) && a.cat.open > 0 {
			a.closeItem()
			return ActNone
		}
		if a.ID() == "config" && a.cfg.key != "" {
			a.leaveOption()
			return ActNone
		}
		if a.Tab == 0 {
			if a.confirm != "" { // Esc cancela a confirmação
				a.confirm = ""
				return ActNone
			}
			return ActQuit
		}
		a.show(0)
		return ActNone
	}
	if a.ID() == "backup" && a.Backups != nil && k.Kind != KRune {
		a.updateBackup(k)
		return ActNone
	}
	if a.ID() == "more" && k.Kind != KRune {
		return a.updateMore(k)
	}
	if a.hasCatalog(a.ID()) && k.Kind != KRune {
		return a.updateCatalog(k)
	}
	if a.ID() == "config" && a.Config != nil && k.Kind != KRune {
		return a.updateConfig(k)
	}
	switch k.Kind {
	case KRune:
		if k.R == 'q' {
			return ActQuit
		}
	case KUp, KWheelUp:
		if a.Cursor > 0 {
			a.Cursor--
		}
		a.confirm = ""
	case KDown, KTab, KWheelDown:
		if a.Cursor < len(homeButtons)-1 {
			a.Cursor++
		}
		a.confirm = ""
	case KEnter, KSpace:
		if a.Tab == 0 {
			return a.pressHome(a.Cursor)
		}
		return a.activate(a.ID())
	}
	return ActNone
}
