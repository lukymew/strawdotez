package ui

import (
	"strings"

	"github.com/lukymew/strawdotez/internal/data"
)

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

// HomeModel é o estado da tela inicial (sem terminal, para ser testável).
type HomeModel struct {
	Items  []HomeItem
	Cursor int
	W, H   int
	Env    string // nome do ambiente, para o cabeçalho
}

// NewHome cria o modelo com os itens padrão.
func NewHome(env string, w, h int) *HomeModel {
	return &HomeModel{Items: HomeItems, Env: env, W: w, H: h}
}

// Chosen devolve o ID do item sob o cursor.
func (m *HomeModel) Chosen() string { return m.Items[m.Cursor].ID }

// Update aplica uma tecla. Esc, Ctrl+C e "q" saem; Enter abre o item (ou sai, se for "quit").
func (m *HomeModel) Update(k Key) Action {
	last := len(m.Items) - 1
	switch k.Kind {
	case KCtrlC, KEsc:
		return ActQuit
	case KUp:
		m.Cursor--
	case KDown, KTab:
		m.Cursor++
	case KHome, KPgUp:
		m.Cursor = 0
	case KEnd, KPgDn:
		m.Cursor = last
	case KRune:
		if k.R == 'q' {
			return ActQuit
		}
	case KEnter, KSpace:
		if m.Chosen() == "quit" {
			return ActQuit
		}
		return ActOpen
	}
	if m.Cursor < 0 {
		m.Cursor = 0
	}
	if m.Cursor > last {
		m.Cursor = last
	}
	return ActNone
}

// ViewHome monta a tela inicial: uma coluna, um item por linha.
func ViewHome(m *HomeModel, d *data.Data, th Theme) string {
	w := m.W
	if w < 20 {
		w = 20
	}
	var lines []string
	head := d.M("menu_header", m.Env)
	lines = append(lines, th.c("1;36", " "+fit(th.label(head), w-2)))
	lines = append(lines, th.c("2", strings.Repeat("─", w)))
	for i, it := range m.Items {
		text := fit(th.label(it.Icon+" "+d.M(it.Key)), w-4)
		if i == m.Cursor {
			lines = append(lines, th.c("7", " "+text+"  "))
		} else {
			lines = append(lines, " "+text)
		}
		lines = append(lines, "") // espaço entre itens: mais fácil de tocar
	}
	for len(lines) < m.H-2 {
		lines = append(lines, "")
	}
	lines = append(lines, th.c("2", strings.Repeat("─", w)))
	lines = append(lines, " "+th.c("2", d.M("home_hint")))
	return strings.Join(lines, "\n")
}
