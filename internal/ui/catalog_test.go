package ui

import (
	"errors"
	"strings"
	"testing"

	"github.com/lukymew/strawdotez/internal/app"
)

type fakeCat struct{}

func (fakeCat) Items(tab string) []app.Item {
	on := true
	return []app.Item{
		{Group: "new", Choices: []app.Choice{{Key: "new_" + tab, Safe: true}}},
		{Title: "utils", Group: "project", Desc: "coisas", On: &on, Choices: []app.Choice{{Key: "do_off", Args: []string{"store", "off", "utils"}}}},
		{Title: "casa", Group: "mine", Choices: []app.Choice{{Key: "do_install"}, {Key: "do_edit", Safe: true}}},
	}
}

func TestAbasCatalogo(t *testing.T) {
	for _, size := range [][2]int{{40, 24}, {110, 8}} {
		for _, tab := range []string{"Perfis", "Scripts"} {
			a := newApp(size[0], size[1])
			a.Catalog = fakeCat{}
			for k, v := range map[string]string{"new_store": "Criar", "new_profiles": "Criar", "new_scripts": "Criar",
				"do_off": "Desligar", "do_install": "Instalar", "do_edit": "Editar", "confirm": "Confirmar: %s", "mine": "seu"} {
				a.D.Msg[k] = v
			}
			a.Catalog = fakeCat{}
			if tab == "Perfis" {
				a.activate("more")
				a.open("profiles")
			} else {
				a.activate("scripts")
			}
			if tapOn(t, a, "+ Criar") != ActRun || !a.Run.Safe {
				t.Fatal("criar roda direto")
			}
			tapOn(t, a, "utils")
			if tapOn(t, a, "[ Desligar ]") != ActNone {
				t.Fatal("um toque só não muda")
			}
			if tapOn(t, a, "Confirmar: Desligar") != ActRun || a.Run.Args[2] != "utils" {
				t.Fatalf("%v %s: %+v", size, tab, a.Run)
			}
			a.Update(Key{Kind: KEsc})
			tapOn(t, a, "casa")
			if tapOn(t, a, "Editar") != ActRun {
				t.Fatal("editar não pede confirmação")
			}
			if tab == "Perfis" { // o perfil abre no lugar: tocar nele de novo fecha
				tapOn(t, a, "casa")
			} else {
				tapOn(t, a, "Voltar")
			}
			if a.cat.open != 0 {
				t.Fatal("Voltar")
			}
		}
	}
}

// Com emojis ligados as marcas dos pacotes ganham cor; desligados, ficam simples.
func TestMarcasDosPacotes(t *testing.T) {
	for plain, want := range map[bool][3]string{true: {"○", "●", "✔"}, false: {"⚪", "🟢", "✅"}} {
		th := Theme{Plain: plain}
		got := [3]string{th.checkMark(false, false), th.checkMark(false, true), th.checkMark(true, false)}
		if got != want {
			t.Fatalf("plain=%v: %v", plain, got)
		}
	}
}

func TestExtraSemSairDoMenu(t *testing.T) {
	a := newApp(46, 40)
	a.Catalog = &app.Catalog{Home: t.TempDir(), Off: func() []string { return nil }}
	c := app.Choice{Key: "do_off", Args: []string{"store", "off", "git"}, Quiet: true}
	a.Quiet = func(app.Choice) error { return nil }
	a.D.Msg["addon_off"] = "Desligado"
	a.activate("more")
	if a.runChoice(c) != ActNone || !strings.Contains(a.View(), "Desligado") {
		t.Fatal("desliga sem sair e avisa")
	}
	a.Update(Key{Kind: KDown})
	if strings.Contains(a.View(), "Desligado") {
		t.Fatal("o aviso some no próximo toque")
	}
	a.Quiet = func(app.Choice) error { return errors.New("pergunta") }
	if a.runChoice(c) != ActRun {
		t.Fatal("com erro vai para o terminal")
	}
}
