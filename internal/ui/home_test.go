package ui

import (
	"strings"
	"testing"

	"github.com/lukymew/strawdotez/internal/data"
)

func homeData() *data.Data {
	return &data.Data{Msg: map[string]string{
		"menu_header": "Ambiente: %s", "menu_tools": "Ferramentas", "menu_profiles": "Perfis",
		"menu_about": "Versão", "menu_scripts": "Scripts", "menu_config": "Config",
		"quit": "Sair", "home_hint": "enter abre",
	}}
}

func TestHomeNavegacao(t *testing.T) {
	m := NewHome("Termux", 40, 20)
	m.Update(Key{Kind: KUp})
	if m.Cursor != 0 {
		t.Fatalf("cursor passou do topo: %d", m.Cursor)
	}
	for i := 0; i < 20; i++ {
		m.Update(Key{Kind: KDown})
	}
	if m.Chosen() != "quit" {
		t.Fatalf("esperava quit no fim, veio %s", m.Chosen())
	}
	m.Update(Key{Kind: KHome})
	if m.Chosen() != "tools" {
		t.Fatalf("home deveria ir para tools, veio %s", m.Chosen())
	}
}

func TestHomeAcoes(t *testing.T) {
	m := NewHome("Termux", 40, 20)
	m.Update(Key{Kind: KDown})
	if a := m.Update(Key{Kind: KEnter}); a != ActOpen || m.Chosen() != "profiles" {
		t.Fatalf("enter deveria abrir profiles: %v %s", a, m.Chosen())
	}
	if m.Update(Key{Kind: KEsc}) != ActQuit || m.Update(Key{Kind: KCtrlC}) != ActQuit {
		t.Fatal("esc e ctrl+c devem sair")
	}
	if m.Update(Key{Kind: KRune, R: 'q'}) != ActQuit {
		t.Fatal("q deve sair")
	}
	m.Update(Key{Kind: KEnd})
	if m.Update(Key{Kind: KEnter}) != ActQuit {
		t.Fatal("enter em Sair deve sair")
	}
}

func TestViewHome(t *testing.T) {
	m := NewHome("Termux", 30, 20)
	v := ViewHome(m, homeData(), Theme{Plain: true})
	for _, want := range []string{"Ambiente: Termux", "Ferramentas", "Perfis", "Scripts", "Config", "Versão", "Sair", "enter abre"} {
		if !strings.Contains(v, want) {
			t.Errorf("faltou %q na tela:\n%s", want, v)
		}
	}
	if strings.Contains(v, "🧰") || strings.Contains(v, "\x1b[") {
		t.Error("tema plain sem cor não deve ter emoji nem escape")
	}
	// largura estreita não quebra
	m.W = 10
	_ = ViewHome(m, homeData(), Theme{Color: true})
}
