package ui

import "testing"

func TestFundoDoTerminal(t *testing.T) {
	if got := (Theme{Color: true, Palette: PaletteByID("straw")}).screenColor(); got != "\x1b]11;#0e141b\x07" {
		t.Fatalf("%q", got)
	}
	if (Theme{Color: true, Palette: PaletteByID("default")}).screenColor() != screenReset {
		t.Fatal("tema sem fundo devolve o do terminal")
	}
	if (Theme{Palette: PaletteByID("straw")}).screenColor() != "" {
		t.Fatal("sem cor não mexe no terminal")
	}
}
