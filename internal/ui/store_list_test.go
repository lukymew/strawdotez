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
	a.StoreView = viewShort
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

// Por padrão a lista mostra a descrição de todos; a Config alterna os três jeitos.
func TestLojaJeitos(t *testing.T) {
	a := newApp(45, 40)
	a.Config = fakeSettings{}
	saved := "?"
	a.SetView = func(v string) error { saved = v; return nil }
	described := func() int {
		n := 0
		for _, l := range strings.Split(a.View(), "\n") {
			for _, e := range a.Tools.Visible() {
				if strings.Trim(l, " │") == e.Label() {
					n++
					break
				}
			}
		}
		return n
	}
	a.activate("store")
	all := len(a.Tools.Visible())
	if described() != all {
		t.Fatalf("a lista mostra todas as descrições:\n%s", a.View())
	}
	for _, want := range []struct {
		view string
		n    int
	}{{viewShort, 1}, {viewBoxes, all}, {viewList, all}} {
		a.configTap("storeview")
		if a.StoreView != want.view || saved != want.view || described() != want.n {
			t.Fatalf("%q: %d descrições\n%s", a.StoreView, described(), a.View())
		}
	}
}

type fakeSettings struct{}

func (fakeSettings) Keys() []string              { return nil }
func (fakeSettings) Get(string) string           { return "" }
func (fakeSettings) Options(string) []app.Option { return nil }

func TestAreaPequena(t *testing.T) {
	a := newApp(45, 40)
	a.activate("store")
	if !strings.Contains(a.View(), "ᶜˡⁱ") || !strings.Contains(a.View(), "ⁿᵉᵗ") {
		t.Fatalf("a área do pacote deveria ser pequena:\n%s", a.View())
	}
}
