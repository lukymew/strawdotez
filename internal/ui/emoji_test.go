package ui

import (
	"strings"
	"testing"
)

// Com a opção desligada não pode sobrar emoji em nenhuma tela.
func TestSemEmojisEmNenhumaTela(t *testing.T) {
	for _, size := range [][2]int{{48, 60}, {48, 24}, {110, 30}} {
		a := newApp(size[0], size[1])
		a.Catalog = fakeCat{}
		check := func(where string) {
			for _, r := range a.View() {
				if r >= 0x1F000 || r == 0xFE0F || strings.ContainsRune(colorSymbols, r) {
					t.Errorf("%v %s: sobrou %q", size, where, r)
					return
				}
			}
		}
		for i, tab := range appTabs {
			a.show(i)
			check(tab.ID)
		}
		for _, sub := range []string{"profiles", "scripts", "addons"} {
			a.activate(sub)
			check(sub)
		}
		a.show(tabIndex("store"))
		a.storeTap("seg:proj")
		check("projetos")
	}
}

func TestPerfisNaLoja(t *testing.T) {
	a := newApp(48, 40)
	a.Catalog = fakeCat{}
	a.show(tabIndex("store"))
	tapOn(t, a, "Perfis")
	if a.ID() != "store" || a.sub != "profiles" {
		t.Fatalf("esperava os Perfis na Loja: %s %q", a.ID(), a.sub)
	}
	tapOn(t, a, "Pacotes")
	if !a.packages() || a.sub != "" {
		t.Fatal("o segmento Pacotes devia voltar à lista")
	}
	a.show(0)
	a.activate("profiles")
	if a.ID() != "store" || a.sub != "profiles" {
		t.Fatal("abrir 'profiles' devia levar à Loja")
	}
}

func TestVersaoNoTopo(t *testing.T) {
	a := newApp(46, 30)
	a.Info.Version = "v9.9.9"
	if !strings.Contains(a.View(), "strawdotez v9.9.9 — ") {
		t.Fatal("a versão deveria aparecer em cima")
	}
	a.Info.Version = "dev"
	if strings.Contains(a.View(), "dev —") {
		t.Fatal("build local não mostra versão")
	}
}
