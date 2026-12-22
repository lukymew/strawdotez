package ui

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
