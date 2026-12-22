package ui

import (
	"strconv"
	"strings"
)

// Prévia do tema do Termux que está valendo, como no protótipo: um prompt de exemplo
// e as cores, sobre o fundo do tema.

// rgbCode converte "#rrggbb" no código de cor (38 = letra, 48 = fundo).
func rgbCode(kind, hex string) string {
	n, err := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	if err != nil || len(hex) != 7 {
		return ""
	}
	return kind + ";2;" + strconv.Itoa(int(n>>16)) + ";" + strconv.Itoa(int(n>>8&255)) + ";" + strconv.Itoa(int(n&255))
}

// previewBlock desenha a caixa da prévia dentro de um grupo da largura w (nil sem cores).
func (a *App) previewBlock(w int) []string {
	if a.TermColors == nil {
		return nil
	}
	colors := a.TermColors()
	bg, fg := rgbCode("48", colors["background"]), rgbCode("38", colors["foreground"])
	if bg == "" || fg == "" {
		return nil
	}
	inner := w - 8
	part := func(color, s string) string {
		if code := rgbCode("38", colors[color]); code != "" {
			return a.Th.c(code+";"+bg, s)
		}
		return a.Th.c(fg+";"+bg, s)
	}
	pad := func(s string, used int) string {
		return s + a.Th.c(bg, strings.Repeat(" ", max(inner-used, 0)))
	}
	sample := clip("straw ~ $ echo \"olá\"", inner)
	line := part("color1", sample)
	if len(sample) > len("straw ~ $ ") {
		line = part("color2", "straw") + part("color4", " ~") + part("color3", " $") + part("foreground", sample[len("straw ~ $"):])
	}
	blocks, used := "", 0
	for i := 1; i <= 7 && used+3 <= inner; i++ {
		blocks += part("color"+strconv.Itoa(i), "██") + a.Th.c(bg, " ")
		used += 3
	}
	out := a.Th.frameBox(w-4, a.Th.label("👀 "+a.D.M("cfg_preview")), "90",
		[]string{pad(line, cells(sample)), pad(blocks, used)})
	side := a.Th.c("90", "│")
	for i := range out {
		out[i] = " " + side + " " + out[i] + " " + side
	}
	return out
}
