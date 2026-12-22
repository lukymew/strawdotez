package ui

import (
	"math"
	"strconv"
	"strings"
	"testing"
)

// contrast é a razão de contraste entre duas cores "#rrggbb" (fórmula da WCAG).
func contrast(a, b string) float64 {
	lum := func(hex string) float64 {
		var sum float64
		for i, v := range strings.Split(triple(hex), ";") {
			c, _ := strconv.ParseFloat(v, 64)
			c /= 255
			if c <= 0.04045 {
				c /= 12.92
			} else {
				c = math.Pow((c+0.055)/1.055, 2.4)
			}
			sum += c * []float64{0.2126, 0.7152, 0.0722}[i]
		}
		return sum
	}
	x, y := lum(a), lum(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

// Todo tema precisa dar para ler: texto, destaques e a linha escolhida.
func TestTemasLegiveis(t *testing.T) {
	for _, s := range schemes {
		check := func(what, fg, bg string, least float64) {
			if got := contrast(fg, bg); got < least {
				t.Errorf("%s: %s com contraste %.1f (mínimo %.1f)", s.id, what, got, least)
			}
		}
		check("texto", s.fg, s.bg, 4.5)
		check("texto fraco", s.dim, s.bg, 3)
		for what, c := range map[string]string{"destaque": s.accent, "grupo": s.group, "ok": s.ok, "aviso": s.warn, "erro": s.err} {
			check(what, c, s.bg, 3)
		}
		text := s.selectedText
		if text == "" {
			text = s.accent
		}
		check("linha escolhida", text, s.selected, 3)
		check("barra", s.dim, s.statusBar, 2.5)
	}
}

// O Dracula usa as cores do tema oficial do VS Code, com o roxo de destaque.
func TestDraculaFiel(t *testing.T) {
	p := PaletteByID("dracula")
	for code, hex := range map[string]string{"36": "#bd93f9", "94": "#ff79c6", "2": "#6272a4"} {
		if p.colors[code] != rgb(hex) {
			t.Errorf("%s: %q", code, p.colors[code])
		}
	}
	if p.screen != "#282a36" {
		t.Error(p.screen)
	}
}
