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
		if t.ID == id && a.hasScreen(id) {
			a.cmd.addons = false // tocar na aba volta à lista dela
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

// hasScreen diz se a aba tem tela própria em Go.
func (a *App) hasScreen(id string) bool {
	switch id {
	case "home", "tools", "more":
		return true
	case "store":
		return a.NewTools != nil
	case "backup":
		return a.Backups != nil
	case "config":
		return a.Config != nil
	}
	return a.Catalog != nil // perfis e scripts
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
					if a.ID() == "tools" && !a.cmd.addons {
						return a.chooseCommand(i)
					}
					if a.ID() == "more" {
						return a.chooseMore(i)
					}
					if a.ID() == "config" {
						return a.chooseConfig(i)
					}
					if a.hasCatalog() {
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
		if a.hasCatalog() && a.cat.open > 0 {
			a.closeItem()
			return ActNone
		}
		if a.ID() == "tools" && a.cmd.addons {
			a.cmd.addons = false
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
	if a.ID() == "tools" && !a.cmd.addons && k.Kind != KRune {
		return a.updateCommands(k)
	}
	if a.ID() == "more" && k.Kind != KRune {
		return a.updateMore(k)
	}
	if a.hasCatalog() && k.Kind != KRune {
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
