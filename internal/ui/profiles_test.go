package ui

import (
	"strings"
	"testing"

	"github.com/lukymew/strawdotez/internal/app"
)

type profCat struct{}

func (profCat) Items(string) []app.Item {
	return []app.Item{
		{Title: "web", Group: "project", Pkgs: []string{"nodejs", "python"},
			Choices: []app.Choice{{Key: "do_install", Pkgs: []string{"nodejs", "python"}}}},
		{Title: "outro", Group: "mine", Choices: []app.Choice{{Key: "do_edit", Safe: true}}},
	}
}

func TestPerfilAbreNoLugar(t *testing.T) {
	a := newApp(48, 40)
	a.Catalog = profCat{}
	a.activate("profiles")
	if strings.Contains(a.View(), "nodejs") {
		t.Fatal("fechado não mostra os pacotes")
	}
	a.chooseCatalog(0)
	v := a.View()
	if !strings.Contains(v, "nodejs") || !strings.Contains(v, "outro") {
		t.Fatal("aberto mostra os pacotes sem sair da lista")
	}
	if a.chooseCatalog(1) != ActNone || a.chooseCatalog(1) != ActRun {
		t.Fatal("instalar pede o segundo toque")
	}
	a.back()
	if a.sub != "profiles" || a.cat.open != 0 || a.cat.cursor != 0 {
		t.Fatalf("voltar fecha o perfil: %q %d %d", a.sub, a.cat.open, a.cat.cursor)
	}
}

func TestSituacaoDoPerfil(t *testing.T) {
	for _, c := range []struct {
		have []string
		want string
	}{{nil, ""}, {[]string{"python"}, "◐ "}, {[]string{"python", "nodejs"}, "✔ "}} {
		a := newApp(48, 40)
		a.Catalog = profCat{}
		a.InstalledAll = func([]string) map[string]bool {
			m := map[string]bool{}
			for _, p := range c.have {
				m[p] = true
			}
			return m
		}
		a.activate("profiles")
		v := a.View()
		if c.want == "" && (strings.Contains(v, "◐") || strings.Contains(v, "✔")) {
			t.Fatal("sem nada instalado não há marca")
		}
		if c.want != "" && !strings.Contains(v, c.want) {
			t.Fatalf("%v: falta %q", c.have, c.want)
		}
	}
}
