package ui

import (
	"strconv"
	"strings"
)

// Prévia do tema do Termux que está valendo, como no protótipo: comandos de exemplo
// e as 16 cores, sobre o fundo do tema.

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
	theme, pending := a.chosen("theme")
	colors := a.termColors()
	if pending && a.ThemeColors != nil { // mostra o escolhido antes do Aplicar
		if chosen := a.ThemeColors(theme); chosen != nil {
			colors = chosen
		}
	}
	bg, fg := rgbCode("48", colors["background"]), rgbCode("38", colors["foreground"])
	if bg == "" || fg == "" {
		return nil
	}
	inner := w - 8
	type piece struct{ color, text string }
	var body []string
	// line pinta os pedaços sobre o fundo do tema, cortando no que couber
	line := func(pieces ...piece) {
		out, used := "", 0
		for _, p := range pieces {
			if inner <= used {
				break
			}
			text := p.text
			if cells(text) > inner-used { // o clip tira espaços das pontas: só quando precisa
				text = clip(text, inner-used)
			}
			code := rgbCode("38", colors[p.color])
			if code == "" {
				code = fg
			}
			out += a.Th.c(code+";"+bg, text)
			used += cells(text)
		}
		body = append(body, out+a.Th.c(bg, strings.Repeat(" ", max(inner-used, 0))))
	}
	prompt := func(command string) {
		line(piece{"color2", "straw"}, piece{"color4", " ~"}, piece{"color3", " $ "}, piece{"foreground", command})
	}
	prompt("ls")
	line(piece{"color4", "docs/  "}, piece{"color2", "menu.sh  "}, piece{"color1", "bkp.zip  "}, piece{"foreground", "nota.txt"})
	prompt("git status")
	line(piece{"color1", "  M .zshrc  "}, piece{"color2", "A .vimrc  "}, piece{"color3", "? tmp"})
	prompt("echo \"olá\"")
	line(piece{"foreground", "olá "}, piece{"color5", "123 "}, piece{"color6", "https://termux.dev"})
	line()
	for _, first := range []int{0, 8} { // as 16 cores: normais e fortes
		var blocks []piece
		for i := first; i < first+8; i++ {
			blocks = append(blocks, piece{"color" + strconv.Itoa(i), "███"})
		}
		line(blocks...)
	}
	title := "👀 " + a.D.M("cfg_preview")
	if theme != "" {
		title += " · " + a.value("theme", theme)
	}
	out := a.Th.frameBox(w-4, a.Th.label(title), "90", body)
	side := a.Th.c("90", "│")
	for i := range out {
		out[i] = " " + side + " " + out[i] + " " + side
	}
	return out
}
