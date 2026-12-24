package ui

import "testing"

func TestAbaFerramentas(t *testing.T) {
	for _, size := range [][2]int{{46, 40}, {46, 20}, {110, 9}} {
		a := newApp(size[0], size[1])
		a.Catalog, a.Config = fakeCat{}, &fakeCfg{"pt"}
		press := func(name string) Action {
			a.activate("tools")
			a.confirm, a.free = "", false
			for i, c := range commands { // em tela baixa a lista rola até o cursor
				if c.name == name {
					a.cursorAt = i
				}
			}
			return tapOn(t, a, name)
		}
		if press("straw doctor") != ActOpen || a.Open != "doctor" {
			t.Fatal("doctor", a.Open)
		}
		if press("straw update") != ActNone {
			t.Fatal("update pede o 2º toque")
		}
		if tapOn(t, a, "confirm") != ActOpen || a.Open != "update" {
			t.Fatal("2º toque atualiza", a.Open)
		}
		press("straw tools")
		if a.ID() != "store" || !a.inTools() {
			t.Fatal("tools leva à Loja")
		}
		press("straw store")
		if a.catID() != "store" {
			t.Fatal("addons")
		}
		a.reload() // depois de executar algo, continua nos addons
		if a.catID() != "store" {
			t.Fatal("deveria continuar nos addons")
		}
		a.Update(Key{Kind: KEsc})
		if a.catID() != "" || a.ID() != "tools" {
			t.Fatal("Esc volta à lista")
		}
	}
}
