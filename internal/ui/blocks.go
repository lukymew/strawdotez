package ui

import "strings"

// Os blocos do menu: fundo cheio, sem borda. Meia linha ("▀") fecha cada um, então
// sobra só meia linha de respiro entre um bloco e o de baixo. A última coluna fica
// livre para separar os blocos lado a lado.

// rule marca uma linha de separação; View a desenha na largura da tela.
const rule = "\x00"

// shade é a cor do bloco (o escolhido é mais claro), sem o 38/48 do começo.
func (t Theme) shade(sel bool) string {
	v := t.Palette.block
	if sel {
		v = t.Palette.blockSel
	}
	switch {
	case v != "":
		return v
	case sel:
		return "5;24"
	}
	return "5;236"
}

// on pinta s com o fundo do bloco, mesmo depois das cores de dentro.
func (t Theme) on(sel bool, s string) string {
	if !t.Color {
		return s
	}
	bg := "\x1b[48;" + t.shade(sel) + "m"
	return bg + strings.ReplaceAll(s, "\x1b[0m", "\x1b[0m"+bg) + "\x1b[0m"
}

// tail é o fecho do bloco: a metade de cima pintada.
func (t Theme) tail(w int, sel bool) string {
	return t.c("38;"+t.shade(sel), strings.Repeat("▀", w-1)) + " "
}

// row é uma linha de bloco de w colunas; content tem w-4. O escolhido ganha uma barra.
func (t Theme) row(w int, sel bool, content string) string {
	mark := " "
	if sel {
		mark = t.c("36", "▌")
	}
	return t.on(sel, mark+" "+content+" ") + " "
}

// frameBox monta um bloco com linhas já prontas, cada uma com w-4 colunas.
func (t Theme) frameBox(w int, title string, sel bool, body []string) []string {
	var out []string
	if title != "" {
		title = clip(strings.ToUpper(title), w-4)
		out = append(out, t.row(w, sel, t.c("36", fill(title, w-4))))
	}
	for _, l := range body {
		out = append(out, t.row(w, sel, l))
	}
	return append(out, t.tail(w, sel))
}

// box é um bloco de texto: text é a cor da primeira linha (as demais ficam apagadas).
func (t Theme) box(w int, sel bool, text string, lines ...string) []string {
	body := make([]string, len(lines))
	for i, l := range lines {
		color := text
		if i > 0 {
			color = "2"
		}
		body[i] = t.c(color, fill(l, w-4))
	}
	return t.frameBox(w, "", sel, body)
}

// bubble é o bloco das abas: sem folga dos lados, para o nome caber. body tem w-1 colunas.
func (t Theme) bubble(w int, sel bool, body []string) []string {
	var out []string
	for _, l := range body {
		out = append(out, t.on(sel, l)+" ")
	}
	return append(out, t.tail(w, sel))
}
