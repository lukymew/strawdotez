package ui

import "strings"

// ActOpen: o usuário escolheu um item da tela inicial (veja HomeModel.Chosen).
const ActOpen Action = 100

// HomeItem é uma linha da tela inicial. ID é o que o laço recebe (tools, profiles, ...).
type HomeItem struct {
	ID   string
	Icon string
	Key  string // chave da mensagem (sem o prefixo straw_)
}

// HomeItems são os itens da tela inicial, na ordem em que aparecem. "quit" fica sempre por último.
var HomeItems = []HomeItem{
	{"tools", "🧰", "menu_tools"},
	{"profiles", "🎭", "menu_profiles"},
	{"scripts", "📜", "menu_scripts"},
	{"config", "⚙️", "menu_config"},
	{"about", "ℹ️", "menu_about"},
	{"quit", "👋", "quit"},
}

type homeButton struct {
	id, key, sub, color string
	ask                 bool // muda arquivos: pede um segundo toque
}

// homeButtons são os botões da aba Início; os quatro primeiros são os principais.
var homeButtons = []homeButton{
	{"update", "menu_update", "sub_update", "36", true},
	{"diff", "menu_diff", "sub_diff", "36", false},
	{"apply", "menu_apply", "sub_apply", "32", true},
	{"undo", "menu_undo", "sub_undo", "33", true},
	{"tools", "btn_tools", "", "36", false},
	{"about", "btn_about", "", "36", false},
	{"quit", "quit", "", "31", false},
}

const mainButtons = 4

// pressHome toca num botão do Início; os que mudam arquivos pedem confirmação.
func (a *App) pressHome(i int) Action {
	b := homeButtons[i]
	a.Cursor = i
	if !b.ask {
		a.confirm = ""
		return a.activate(b.id)
	}
	if a.confirm != b.id {
		a.confirm = b.id
		return ActNone
	}
	a.confirm = ""
	return a.activate(b.id)
}

// homeZone marca como tocável um retângulo de h linhas.
func (a *App) homeZone(x, y, w, h int, id string) {
	for i := range h {
		a.zones = append(a.zones, zone{x, x + w, y + i, "home:" + id})
	}
}

// cards desenha os botões em duas colunas (principais) e três (os outros).
// sub mostra a explicação de cada botão principal.
func (a *App) cards(top, x, w int, sub bool) []string {
	var lines []string
	row := func(ids []int, cw int) {
		var cols [][]string
		for n, i := range ids {
			b := homeButtons[i]
			label := a.Th.label(a.D.M(b.key))
			text := []string{center(label, cw-4)}
			color := b.color
			if i == a.Cursor {
				color = "1;33"
			}
			if sub && i < mainButtons {
				text = append(text, center(a.D.M(b.sub), cw-4))
			}
			if a.confirm == b.id {
				text[0] = center(a.D.M("confirm_btn"), cw-4)
				color = "1;33"
			}
			textColor := color
			if i == a.Cursor {
				textColor = "7"
			}
			cols = append(cols, a.Th.box(cw, "", color, textColor, text...))
			a.homeZone(x+1+n*cw, top+len(lines), cw, len(text)+2, b.id)
		}
		for l := range cols[0] {
			line := " "
			for _, c := range cols {
				line += c[l]
			}
			lines = append(lines, line)
		}
	}
	cw := (w - 2) / 2
	row([]int{0, 1}, cw)
	row([]int{2, 3}, cw)
	row([]int{4, 5, 6}, (w-2)/3)
	return lines
}

// column empilha os botões em caixas, um embaixo do outro.
func (a *App) column(top, x, w int) []string {
	var lines []string
	for i, b := range homeButtons {
		text, color := a.Th.label(a.D.M(b.key)), b.color
		if a.confirm == b.id {
			text = a.D.M("confirm_btn")
		}
		textColor := color
		if i == a.Cursor {
			color, textColor = "1;33", "7"
		}
		a.homeZone(x+1, top+len(lines), w-2, 3, b.id)
		lines = append(lines, prefix(a.Th.box(w-2, "", color, textColor, center(text, w-6)))...)
	}
	return lines
}

// flat é o plano B para telas pequenas: um botão por linha, rolando até o cursor.
func (a *App) flat(top, x, w, rows int) []string {
	var lines []string
	for i := max(a.Cursor-rows+1, 0); i < len(homeButtons) && len(lines) < rows; i++ {
		b := homeButtons[i]
		text := a.Th.label(a.D.M(b.key))
		if a.confirm == b.id {
			text = a.D.M("confirm_btn")
		}
		label := " " + clip(text, w-4) + " "
		a.homeZone(x+1, top+len(lines), cells(label), 1, b.id)
		if i == a.Cursor {
			label = a.Th.c("7", label)
		} else {
			label = a.Th.c(b.color, label)
		}
		lines = append(lines, " "+label)
	}
	return lines
}

// homeNote explica o que o segundo toque vai fazer.
func (a *App) homeNote() string {
	switch a.confirm {
	case "update":
		return a.D.M("ask_update")
	case "apply":
		return a.D.M("ask_apply")
	case "undo":
		if a.Backups == nil {
			return a.D.M("undo_none")
		}
		list, err := a.Backups.List()
		if err != nil || len(list) == 0 {
			return a.D.M("undo_none")
		}
		return a.D.M("ask_undo", list[0].When.Format("02/01 15:04"))
	}
	return ""
}

// viewHome monta a aba Início; top é a linha da tela onde ela começa.
func (a *App) viewHome(top int) []string {
	wide := a.wide()
	w, x := a.W, 0
	if wide {
		w = a.W / 2
		x = w
	}
	room := a.H - top

	var info []string
	panel := func(title string, lines ...string) {
		if w >= 16 {
			info = append(info, prefix(a.Th.box(w-2, title, "36", "1;36", lines...))...)
		}
	}
	if (wide && room >= 12) || (!wide && room >= 28) {
		var art []string
		for _, l := range logo {
			art = append(art, center(l, w-6))
		}
		panel("strawdotez", art...)
	}
	if (wide && room >= 4) || (!wide && room >= 17) {
		panel("", a.D.M("home_env", a.Info.Env))
	}

	left := room
	if !wide {
		left -= len(info)
	}
	var note []string
	if n := a.homeNote(); n != "" {
		note = []string{" " + a.Th.c("33", clip(n, w-2))}
		left -= 1
	}

	start := top + len(note)
	if !wide {
		start += len(info)
	}
	var buttons []string
	switch {
	case w >= 38 && left >= 11:
		buttons = a.cards(start, x, w, true)
	case w >= 38 && left >= 9:
		buttons = a.cards(start, x, w, false)
	case w >= 22 && left >= 3*len(homeButtons): // tela estreita e alta: uma coluna
		buttons = a.column(start, x, w)
	default:
		if !wide {
			start -= len(info)
			info, left = nil, room-len(note)
		}
		buttons = a.flat(start, x, w, max(left, 1))
	}
	buttons = append(note, buttons...)
	if wide {
		return columns(info, buttons, w)
	}
	return append(info, buttons...)
}

func prefix(lines []string) []string {
	for i := range lines {
		lines[i] = " " + lines[i]
	}
	return lines
}

// homeID lê o botão tocado numa zona do Início.
func homeID(zone string) (int, bool) {
	id, ok := strings.CutPrefix(zone, "home:")
	if !ok {
		return 0, false
	}
	for i, b := range homeButtons {
		if b.id == id {
			return i, true
		}
	}
	return 0, false
}
