package ui

import "testing"

type temaCfg struct{ fakeCfg }

func (*temaCfg) Keys() []string { return []string{"theme"} }

func TestSetasDosTemas(t *testing.T) {
	a := newApp(48, 40)
	a.Config = &temaCfg{}
	a.SetTheme = func(string) error { return nil }
	a.show(tabIndex("config"))
	a.View()
	start := a.Th.Palette.ID
	a.configTap("next:menutheme")
	a.configTap("prev:menutheme")
	if PaletteByID(a.Th.Palette.ID).ID != PaletteByID(start).ID {
		t.Fatalf("ir e voltar devia manter o tema do menu: %q", a.Th.Palette.ID)
	}
	a.configTap("prev:menutheme")
	if a.Th.Palette.ID != PaletteByID(start).prev().ID {
		t.Fatalf("voltar: %q", a.Th.Palette.ID)
	}
	if ids := a.configIDs(); ids[a.cfg.cursor] != "menutheme" {
		t.Fatalf("o destaque devia ficar na opção: %s", ids[a.cfg.cursor])
	}
}
