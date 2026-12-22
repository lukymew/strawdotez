package app

import (
	"strings"
	"testing"
)

func TestConfig(t *testing.T) {
	b, put, get := setup(t)
	const toml = ".config/chezmoi/chezmoi.toml"
	put(toml, "[data]\n    lang = \"pt\"\n    banner = true\n[edit]\n    command = \"micro\"\n")
	var ran []string
	c := &Config{Home: b.Home, Env: "termux", Backups: b,
		Run: func(n string, a ...string) error { ran = append(ran, n+" "+strings.Join(a, " ")); return nil },
		Has: func(string) bool { return true }, Install: func(string) error { return nil }}
	if c.Get("lang") != "pt" || c.Get("shell") != "bash" {
		t.Fatal(c.Get("lang"), c.Get("shell"))
	}
	for _, kv := range [][2]string{{"lang", "en"}, {"shell", "zsh"}, {"banner", "false"}, {"keyboard", "true"}} {
		if err := c.Apply(map[string]string{kv[0]: kv[1]}); err != nil || c.Get(kv[0]) != kv[1] {
			t.Fatal(kv, err, get(toml))
		}
	}
	s := get(toml)
	if !strings.Contains(s, "banner = false") || !strings.Contains(s, "command = \"micro\"") || strings.Index(s, "shell") > strings.Index(s, "[edit]") {
		t.Fatalf("arquivo errado:\n%s", s)
	}
	if !strings.Contains(get(toml), "keyboard = true") {
		t.Fatal("keyboard sem aspas:", get(toml))
	}
	if len(ran) != 4 || ran[0] != "chezmoi apply" {
		t.Fatal(ran)
	}
	if list, _ := b.List(); len(list) == 0 {
		t.Fatal("deveria ter backup antes de aplicar")
	}
	if c.Apply(map[string]string{"lang": `x"`}) == nil || c.Apply(map[string]string{"name": "a"}) == nil {
		t.Fatal("valor ou opção inválidos deveriam falhar")
	}
	b.Files = func() ([]string, error) { return []string{"../x"}, nil }
	if c.Apply(map[string]string{"lang": "pt"}) == nil || c.Get("lang") != "en" {
		t.Fatal("sem backup não pode mudar")
	}
}

func TestEmoji(t *testing.T) {
	home := t.TempDir()
	if Emoji(home) {
		t.Fatal("padrão é desligado")
	}
	if err := SetEmoji(home, true); err != nil || !Emoji(home) {
		t.Fatal(err)
	}
	if err := SetEmoji(home, false); err != nil || Emoji(home) || SetEmoji(home, false) != nil {
		t.Fatal(err)
	}
}
