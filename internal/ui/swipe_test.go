package ui

import (
	"strings"
	"testing"
)

func TestArrastarMudaASelecao(t *testing.T) {
	down := Key{Kind: KWheelDown}
	a := newApp(48, 40)
	a.show(tabIndex("more"))
	a.Update(down)
	if a.cursorAt != 1 {
		t.Fatalf("Mais: destaque em %d", a.cursorAt)
	}
	a.show(tabIndex("store"))
	a.StoreView = viewBoxes
	a.Update(down)
	if a.Tools.Cursor != 1 {
		t.Fatalf("Pacotes em caixas: destaque em %d", a.Tools.Cursor)
	}
	a.storeTap("seg:proj")
	a.Update(down)
	if a.shop.cursor != 1 {
		t.Fatalf("Projetos: destaque em %d", a.shop.cursor)
	}
}

func TestRodapeMostraRAM(t *testing.T) {
	if memoryText() == "" {
		t.Skip("sem /proc")
	}
	a := newApp(48, 40)
	for _, id := range []string{"home", "more"} {
		a.show(max(tabIndex(id), 0))
		if !strings.Contains(a.View(), " MB") {
			t.Fatalf("%s: sem a RAM no rodapé", id)
		}
	}
}

func TestArrastarSoRola(t *testing.T) {
	a := newApp(48, 20)
	a.SwipeScroll = true
	a.show(tabIndex("more"))
	a.View()
	a.Update(Key{Kind: KWheelDown})
	a.View()
	if a.cursorAt != 0 || a.scroll == 0 {
		t.Fatalf("devia só rolar: destaque %d, rolagem %d", a.cursorAt, a.scroll)
	}
}
