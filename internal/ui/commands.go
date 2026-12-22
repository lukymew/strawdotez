package ui

import "strconv"

// A aba Ferr. lista os comandos da própria ferramenta. Só entra o que existe.
type command struct {
	id, icon, name, desc string // id: para onde o toque vai
	ask                  bool   // muda arquivos: pede um segundo toque
}

var commands = []command{
	{"doctor", "🩺", "straw doctor", "cmd_doctor", false},
	{"data", "📂", "chezmoi data", "cmd_data", false},
	{"git-status", "🌿", "chezmoi git status", "cmd_git", false},
	{"verify", "✅", "chezmoi verify", "cmd_verify", false},
	{"update", "🔄", "straw update", "cmd_update", true},
	{"store", "🧰", "straw tools", "cmd_tools", false},
	{"profiles", "🎭", "straw profiles", "cmd_profiles", false},
	{"scripts", "📜", "straw scripts", "cmd_scripts", false},
	{"addons", "🧩", "straw store", "cmd_store", false},
	{"config", "🔧", "straw config", "cmd_config", false},
	{"about", "💬", "straw version", "cmd_version", false},
}

func (a *App) chooseCommand(i int) Action {
	c := commands[i]
	a.cursorAt = i
	if c.ask && a.confirm != c.id {
		a.confirm = c.id
		return ActNone
	}
	a.confirm = ""
	return a.activate(c.id)
}

// viewCommands monta a aba; top é a linha da tela onde ela começa.
func (a *App) viewCommands(top int) []string {
	p := &page{}
	a.hint(p, "🔨 "+a.D.M("tools_hint"))
	for i, c := range commands {
		name, desc := c.icon+" "+c.name, a.D.M(c.desc)
		if a.confirm == c.id {
			desc = a.D.M("confirm", c.name)
		}
		if a.H < 16 {
			name, desc = name+" · "+desc, ""
		}
		text := []string{name}
		if desc != "" {
			text = append(text, desc)
		}
		a.card(p, "item:"+strconv.Itoa(i), i == a.cursorAt, text...)
	}
	return a.window(p, top)
}
