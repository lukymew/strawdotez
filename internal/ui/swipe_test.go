package ui

import (
	"strings"
	"testing"

	"github.com/lukymew/strawdotez/internal/proc"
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

func TestIndicadoresSoComAOpcao(t *testing.T) {
	if proc.MemoryMB() == 0 {
		t.Skip("sem /proc")
	}
	a := newApp(48, 40)
	for _, id := range []string{"home", "more"} {
		a.show(max(tabIndex(id), 0))
		if strings.Contains(a.View(), " MB") {
			t.Fatalf("%s: desligado não devia mostrar", id)
		}
		a.Stats = true
		if v := a.View(); !strings.Contains(v, " MB") {
			t.Fatalf("%s: sem a RAM no rodapé", id)
		}
		a.Stats = false
	}
}

func TestArrastarSoRola(t *testing.T) {
	a := newApp(48, 20)
	a.SwipeScroll = map[string]bool{"more": true}
	a.show(tabIndex("more"))
	a.View()
	a.Update(Key{Kind: KWheelDown})
	a.View()
	if a.cursorAt != 0 || a.scroll == 0 {
		t.Fatalf("devia só rolar: destaque %d, rolagem %d", a.cursorAt, a.scroll)
	}
}

func TestArrastarPorAba(t *testing.T) {
	a := newApp(48, 40)
	a.Config = &fakeCfg{}
	a.SetSwipeScroll = func(map[string]bool) error { return nil }
	a.show(tabIndex("config"))
	a.configTap("swipe:store")
	if !a.SwipeScroll["store"] || a.SwipeScroll["more"] {
		t.Fatalf("só a Loja devia rolar: %v", a.SwipeScroll)
	}
	a.configTap("swipe:store")
	if a.SwipeScroll["store"] {
		t.Fatal("o segundo toque volta a selecionar")
	}
}
