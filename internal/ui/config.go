package ui

import "github.com/lukymew/strawdotez/internal/app"

// Settings é o que a aba Config precisa (feito por app.Config).
type Settings interface {
	Keys() []string
	Get(key string) string
	Options(key string) []app.Option
}

// ActApply: aplicar a opção escolhida (App.Key e App.Value).
const ActApply Action = 101

type configPane struct {
	key     string // "" = lista de opções; senão, os valores dela
	cursor  int
	confirm int // valor esperando o 2º toque (índice+1; 0 = nenhum)
}

// value mostra o valor de uma opção em texto legível.
func (a *App) value(key, v string) string {
	switch v {
	case "true":
		return a.D.M("cfg_on")
	case "false":
		return a.D.M("cfg_off")
	}
	for _, o := range a.Config.Options(key) {
		if o.Value == v {
			return o.Name
		}
	}
	return v
}

// configItems são as linhas da tela atual da aba.
func (a *App) configItems() []string {
	p := &a.cfg
	var out []string
	if p.key == "" {
		for _, k := range a.Config.Keys() {
			out = append(out, a.D.M("cfg_"+k)+": "+a.value(k, a.Config.Get(k)))
		}
		state := a.D.M("cfg_off")
		if !a.Th.Plain {
			state = a.D.M("cfg_on")
		}
		theme := a.D.M("cfg_menu_theme") + ": " + PaletteByID(a.Th.Palette.ID).Name
		return append(out, theme, a.D.M("cfg_emoji")+": "+state, a.D.M("cfg_more"))
	}
	out = []string{"[ " + a.D.M("ui_back") + " ]"}
	for i, o := range a.Config.Options(p.key) {
		mark := "  "
		if o.Value == a.Config.Get(p.key) {
			mark = "● "
		}
		label := mark + a.value(p.key, o.Value)
		if p.confirm == i+1 {
			label = "[ " + a.D.M("cfg_apply", a.value(p.key, o.Value)) + " ]"
		}
		out = append(out, label)
	}
	return out
}

func (a *App) chooseConfig(i int) Action {
	p := &a.cfg
	p.cursor = i
	if p.key == "" {
		keys := a.Config.Keys()
		switch {
		case i < len(keys):
			p.key, p.cursor, p.confirm = keys[i], 0, 0
		case i == len(keys): // tema do menu: cada toque passa para o próximo
			next := PaletteByID(a.Th.Palette.ID).next()
			if a.SetTheme != nil && a.SetTheme(next.ID) == nil {
				a.Th.Palette = next
			}
		case i == len(keys)+1: // emojis: vale na hora
			if a.SetEmoji != nil && a.SetEmoji(a.Th.Plain) == nil {
				a.Th.Plain = !a.Th.Plain
			}
		default:
			a.Open = "config-bash"
			return ActOpen
		}
		return ActNone
	}
	opts := a.Config.Options(p.key)
	switch {
	case i == 0:
		a.leaveOption()
	case i > len(opts) || opts[i-1].Value == a.Config.Get(p.key):
		p.confirm = 0
	case p.confirm != i:
		p.confirm = i
	default:
		a.Key, a.Value = p.key, opts[i-1].Value
		a.leaveOption()
		return ActApply
	}
	return ActNone
}

// leaveOption volta à lista, com o cursor na opção que estava aberta.
func (a *App) leaveOption() {
	for i, k := range a.Config.Keys() {
		if k == a.cfg.key {
			a.cfg = configPane{cursor: i}
		}
	}
}

func (a *App) updateConfig(k Key) Action {
	p := &a.cfg
	switch k.Kind {
	case KUp, KWheelUp:
		p.cursor, p.confirm = max(p.cursor-1, 0), 0
	case KDown, KTab, KWheelDown:
		p.cursor, p.confirm = min(p.cursor+1, len(a.configItems())-1), 0
	case KEnter, KSpace:
		return a.chooseConfig(p.cursor)
	}
	return ActNone
}
