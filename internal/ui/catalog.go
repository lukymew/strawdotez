package ui

import "github.com/lukymew/strawdotez/internal/app"

// Catalog é o que as abas Loja, Perfis e Scripts precisam (feito por app.Catalog).
type Catalog interface {
	Items(tab string) []app.Item
}

// ActRun: executar a ação escolhida (App.Run).
const ActRun Action = 102

type catalogPane struct {
	items     []app.Item
	installed map[string]bool // pacotes dos perfis que já estão no aparelho
	cursor    int
	pkg       string // pacote aberto dentro do perfil
	open      int    // item com o detalhe aberto (índice+1; 0 = a lista)
	confirm   int    // ação esperando o 2º toque (índice+1)
}

// catID é o catálogo que a tela atual mostra ("" = nenhum).
func (a *App) catID() string {
	if a.sub == "addons" {
		return "store"
	}
	return a.sub
}

func (a *App) hasCatalog() bool { return a.Catalog != nil && a.sub != "" && a.sub != "uninstall" }

// itemLabel é o texto da linha na lista.
func (a *App) itemLabel(it app.Item) string {
	if it.Group == "new" {
		return "[ + " + a.D.M(it.Choices[0].Key) + " ]"
	}
	mark := ""
	if it.On != nil {
		mark = "✘ "
		if *it.On {
			mark = "✔ "
		}
	}
	label := mark + it.Title
	if it.Group == "mine" {
		label += " (" + a.D.M("mine") + ")"
	}
	return label
}

func (a *App) viewCatalog(top int) []string {
	if a.sub == "profiles" {
		return a.viewProfiles(top)
	}
	p := &a.cat
	if p.open == 0 {
		labels := make([]string, len(p.items))
		for i, it := range p.items {
			labels[i] = a.itemLabel(it)
		}
		return a.listView(top, "", labels, p.cursor)
	}
	it := p.items[p.open-1]
	labels := []string{"[ " + a.D.M("ui_back") + " ]"}
	for i, c := range it.Choices {
		label := "[ " + a.D.M(c.Key) + " ]"
		if p.confirm == i+1 {
			label = "[ " + a.D.M("confirm", a.D.M(c.Key)) + " ]"
		}
		labels = append(labels, label)
	}
	msg := it.Title
	if it.Desc != "" {
		msg += " · " + it.Desc
	}
	if len(it.Choices) > 0 && len(it.Choices[0].Pkgs) > 0 {
		for _, pkg := range it.Choices[0].Pkgs {
			msg += " " + pkg
		}
	}
	// com pouca altura, o texto cede lugar aos botões
	if a.bottom()-top < len(labels)+4 {
		msg = it.Title
	}
	return a.listView(top, msg, labels, p.cursor)
}

// runChoice executa a ação. Ligar e desligar um extra roda aqui mesmo, com um aviso
// curto; o terminal só aparece se falhar ou se houver uma pergunta.
func (a *App) runChoice(c app.Choice) Action {
	a.Run = c
	if !c.Quiet || a.Quiet == nil || a.Quiet(c) != nil {
		return ActRun
	}
	key := "addon_on"
	if c.Key == "do_off" {
		key = "addon_off"
	}
	a.flash, a.confirm, a.cat.confirm = a.D.M(key), "", 0
	items := a.Catalog.Items("store")
	a.cfg.addons = items
	if a.catID() == "store" {
		a.cat.items = items
	}
	return ActNone
}

func (a *App) closeItem() {
	a.cat.cursor, a.cat.open, a.cat.confirm, a.cat.pkg = a.cat.open-1, 0, 0, ""
}

func (a *App) chooseCatalog(i int) Action {
	if a.sub == "profiles" {
		return a.chooseProfile(i)
	}
	p := &a.cat
	p.cursor = i
	if p.open == 0 {
		if i >= len(p.items) {
			return ActNone
		}
		if it := p.items[i]; it.Group == "new" {
			a.Run = it.Choices[0]
			return ActRun
		}
		p.open, p.cursor, p.confirm = i+1, 0, 0
		return ActNone
	}
	choices := p.items[p.open-1].Choices
	switch {
	case i == 0:
		a.closeItem()
	case i > len(choices):
	case !choices[i-1].Safe && p.confirm != i:
		p.confirm = i
	default:
		return a.runChoice(choices[i-1])
	}
	return ActNone
}

func (a *App) updateCatalog(k Key) Action {
	p := &a.cat
	last := len(p.items) - 1
	if p.open > 0 {
		last = len(p.items[p.open-1].Choices)
	}
	if a.sub == "profiles" {
		last = len(a.profileRows()) - 1
		if k.Kind == KWheelUp || k.Kind == KWheelDown {
			p.confirm = 0
			a.swipe(&p.cursor, last+1, k)
			return ActNone
		}
	}
	switch k.Kind {
	case KUp, KWheelUp:
		p.cursor, p.confirm = max(p.cursor-1, 0), 0
	case KDown, KTab, KWheelDown:
		p.cursor, p.confirm = min(p.cursor+1, max(last, 0)), 0
	case KEnter, KSpace:
		return a.chooseCatalog(p.cursor)
	}
	return ActNone
}
