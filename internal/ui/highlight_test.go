package ui

import (
	"regexp"
	"strings"
	"testing"
)

func TestCoresNaoMudamOTexto(t *testing.T) {
	th := Theme{Color: true}
	ansi := regexp.MustCompile("\x1b\\[[0-9;]*m")
	for _, s := range []string{`export PATH="$HOME/bin:$PATH" # caminho`, "  - zsh", "{{- if .termux }}", "[ui]", `a = 'sem fim`, "{{ sem fim", "ação: número"} {
		if got := ansi.ReplaceAllString(th.highlight(s), ""); got != s {
			t.Errorf("texto mudou: %q -> %q", s, got)
		}
	}
	if isDiff([]string{"packages:", "- zsh"}) {
		t.Error("lista yaml não é diferença")
	}
}

// No celular o arquivo aberto também fica dentro da caixa, sem passar da largura.
func TestCaixaNoCelular(t *testing.T) {
	a := newApp(46, 40)
	a.Repo = fakeRepo{}
	a.activate("status")
	tapOn(t, a, "~/.bashrc")
	v := a.View()
	for _, s := range []string{"╭─ ", "│ 1 +novo", "╰───"} {
		if !strings.Contains(v, s) {
			t.Fatalf("falta %q:\n%s", s, v)
		}
	}
}
