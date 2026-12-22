package ui

import "fmt"

// A aba Ferr. lista os comandos da própria ferramenta. Só entra o que existe.
type command struct {
	id, name, desc string // id: para onde o toque vai
	ask            bool   // muda arquivos: pede um segundo toque
}

var commands = []command{
	{"doctor", "straw doctor", "cmd_doctor", false},
	{"update", "straw update", "cmd_update", true},
	{"store", "straw tools", "cmd_tools", false},
	{"profiles", "straw profiles", "cmd_profiles", false},
	{"scripts", "straw scripts", "cmd_scripts", false},
	{"addons", "straw store", "cmd_store", false},
	{"config", "straw config", "cmd_config", false},
	{"data", "chezmoi data", "cmd_data", false},
	{"verify", "chezmoi verify", "cmd_verify", false},
	{"git-status", "chezmoi git status", "cmd_git", false},
	{"about", "straw version", "cmd_version", false},
}

type commandPane struct {
	cursor  int
	confirm int  // comando esperando o 2º toque (índice+1)
	addons  bool // mostrando os addons do shell (straw store)
}

func (a *App) chooseCommand(i int) Action {
	c := commands[i]
	p := &a.cmd
	p.cursor = i
	if c.ask && p.confirm != i+1 {
		p.confirm = i + 1
		return ActNone
	}
	p.confirm = 0
	if c.id == "addons" && a.Catalog != nil {
		p.addons = true
		a.cat = catalogPane{items: a.Catalog.Items("store")}
		return ActNone
	}
	if c.id == "addons" {
		a.Open = "store"
		return ActOpen
	}
	return a.activate(c.id)
}

func (a *App) updateCommands(k Key) Action {
	p := &a.cmd
	switch k.Kind {
	case KUp, KWheelUp:
		p.cursor, p.confirm = max(p.cursor-1, 0), 0
	case KDown, KTab, KWheelDown:
		p.cursor, p.confirm = min(p.cursor+1, len(commands)-1), 0
	case KEnter, KSpace:
		return a.chooseCommand(p.cursor)
	}
	return ActNone
}

// viewCommands monta a aba; top é a linha da tela onde ela começa.
func (a *App) viewCommands(top int) []string {
	labels := make([]string, len(commands))
	for i, c := range commands {
		labels[i] = fmt.Sprintf("%-18s %s", c.name, a.D.M(c.desc))
		if a.cmd.confirm == i+1 {
			labels[i] = "[ " + a.D.M("confirm", c.name) + " ]"
		}
	}
	return a.listView(top, "", labels, a.cmd.cursor)
}
