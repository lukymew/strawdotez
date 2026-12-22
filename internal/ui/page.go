package ui

import "strings"

// Uma página é uma pilha de blocos (caixas, textos, botões) maior que a tela ou não.
// A janela mostra um pedaço dela: segue o cursor no teclado e rola com o dedo.

type block struct {
	lines []string
	zones []zone // y conta a partir do começo do bloco
	focus bool   // o bloco do cursor
}

type page struct{ blocks []block }

func (p *page) add(b block)          { p.blocks = append(p.blocks, b) }
func (p *page) text(lines ...string) { p.add(block{lines: lines}) }

// card é uma caixa tocável: a primeira linha é o título, as outras são a descrição.
func (a *App) card(p *page, id string, on bool, text ...string) {
	a.tagCard(p, id, on, "", text...)
}

// tagCard é a caixa com uma etiqueta roxa no fim da primeira linha (a área do pacote).
func (a *App) tagCard(p *page, id string, on bool, tag string, text ...string) {
	w := a.W - 2
	border, title := "90", "37"
	if on {
		border, title = "36", "1;36"
	}
	body := make([]string, len(text))
	for i, s := range text {
		color := "2"
		if i == 0 {
			color = title
		}
		if i == 0 && tag != "" {
			room := max(w-4-cells(tag), 0)
			body[i] = a.Th.c(color, fill(a.Th.label(s), room)) + a.Th.c("35", fill(tag, w-4-room))
			continue
		}
		body[i] = a.Th.c(color, fill(a.Th.label(s), w-4))
	}
	b := block{lines: prefix(a.Th.frameBox(w, "", border, body)), focus: on}
	for y := range b.lines {
		b.zones = append(b.zones, zone{1, 1 + w, y, id})
	}
	p.add(b)
}

// panel é uma caixa com título em cima da borda. body já vem com a.W-6 colunas.
func (a *App) panel(title string, body []string) []string {
	return prefix(a.Th.frameBox(a.W-2, a.Th.label(title), "90", body))
}

type button struct {
	id, text, color string
}

// buttons desenha botões em caixa, lado a lado, dividindo a largura.
func (a *App) buttons(p *page, list ...button) {
	w := (a.W - 2) / len(list)
	b := block{lines: []string{" ", " ", " "}}
	for n, bt := range list {
		box := a.Th.box(w, "", borderOf(bt.color), bt.color, center(a.Th.label(bt.text), w-4))
		for y := range box {
			b.lines[y] += box[y]
			b.zones = append(b.zones, zone{1 + n*w, 1 + (n+1)*w, y, bt.id})
		}
	}
	p.add(b)
}

// wrap quebra o texto em linhas de até w colunas.
func wrap(s string, w int) []string {
	var out []string
	line := ""
	for _, word := range strings.Fields(s) {
		if line != "" && cells(line)+1+cells(word) > w {
			out = append(out, line)
			line = ""
		}
		line = strings.TrimSpace(line + " " + word)
	}
	if line != "" {
		out = append(out, clip(line, w))
	}
	return out
}

func (a *App) hint(p *page, s string) {
	for _, l := range wrap(a.Th.label(s), a.W-2) {
		p.text(" " + a.Th.c("2", l))
	}
}

// window mostra a parte da página que cabe nas linhas depois de top.
func (a *App) window(p *page, top int) []string {
	rows := max(a.bottom()-a.reserve-top, 1)
	var all []string
	var zones []zone
	start, end := -1, 0
	for _, b := range p.blocks {
		if b.focus {
			start, end = len(all), len(all)+len(b.lines)
		}
		for _, z := range b.zones {
			z.y += len(all)
			zones = append(zones, z)
		}
		all = append(all, b.lines...)
	}
	if !a.free && start >= 0 {
		a.scroll = min(max(a.scroll, end-rows), start)
		if start < rows && end <= rows {
			a.scroll = 0 // no começo, mostra o que vem antes da lista
		}
	}
	a.scroll = min(max(a.scroll, 0), max(len(all)-rows, 0))
	for _, z := range zones {
		if y := z.y - a.scroll; y >= 0 && y < rows {
			z.y = top + y
			a.zones = append(a.zones, z)
		}
	}
	return all[a.scroll:min(a.scroll+rows, len(all))]
}

// swipe leva o destaque de um item para o outro com o dedo, como no Início. Nas
// pontas, a página rola para mostrar o que vem antes ou depois da lista.
func (a *App) swipe(cursor *int, n int, k Key) {
	step := 1
	if k.Kind == KWheelUp {
		step = -1
	}
	if next := *cursor + step; next >= 0 && next < n {
		*cursor, a.free = next, false
		return
	}
	a.scroll, a.free = a.scroll+2*step, true
}
