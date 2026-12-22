package ui

import (
	"strings"
	"testing"

	"github.com/lukymew/strawdotez/internal/app"
)

// A lista de pacotes não tem caixas: o dedo leva o destaque e só o escolhido
// mostra a descrição.
func TestLojaListaDeslizavel(t *testing.T) {
	a := newApp(45, 30)
	a.activate("store")
	vis := a.Tools.Visible()
	// shows diz se a linha logo abaixo do pacote i é a descrição dele.
	shows := func(i int) bool {
		lines := strings.Split(a.View(), "\n")
		for y, l := range lines[:len(lines)-1] {
			if strings.Contains(l, " "+vis[i].Pkg+" ") {
				return strings.TrimSpace(lines[y+1]) == vis[i].Label()
			}
		}
		return false
	}
	if !shows(0) || shows(1) {
		t.Fatalf("só o primeiro mostra a descrição:\n%s", a.View())
	}
	a.Update(Key{Kind: KWheelDown})
	if a.Tools.Cursor != 1 || !shows(1) || shows(0) {
		t.Fatalf("o dedo deveria levar o destaque:\n%s", a.View())
	}
	if len(a.Tools.Marked) != 0 {
		t.Fatal("deslizar não marca")
	}
	for range len(vis) + 10 {
		a.Update(Key{Kind: KWheelDown})
		a.View()
	}
	if a.Tools.Cursor != len(vis)-1 || !strings.Contains(a.View(), "clear") {
		t.Fatalf("no fim, os botões aparecem:\n%s", a.View())
	}
}

// A Config volta a Loja para as caixas, com a descrição em todos os pacotes.
func TestLojaEmCaixas(t *testing.T) {
	a := newApp(45, 40)
	a.Config = fakeSettings{}
	saved := false
	a.SetBoxes = func(on bool) error { saved = on; return nil }
	a.configTap("storeview")
	if !a.StoreBoxes || !saved {
		t.Fatal("deveria gravar as caixas")
	}
	a.activate("store")
	for _, e := range a.Tools.Visible() {
		if !strings.Contains(a.View(), "  "+e.Label()) {
			t.Fatalf("falta a descrição de %s:\n%s", e.Pkg, a.View())
		}
	}
	if strings.Count(a.View(), "╭") < 10 {
		t.Fatalf("deveria ter uma caixa por pacote:\n%s", a.View())
	}
}

type fakeSettings struct{}

func (fakeSettings) Keys() []string              { return nil }
func (fakeSettings) Get(string) string           { return "" }
func (fakeSettings) Options(string) []app.Option { return nil }
