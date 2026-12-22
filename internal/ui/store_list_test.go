package ui

import (
	"strings"
	"testing"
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
