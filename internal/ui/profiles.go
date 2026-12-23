package ui

import "strconv"

// Os Perfis não trocam de tela: tocar num deles abre ali mesmo o que ele instala.

// profileRow é uma parada do destaque: um perfil (choice -1) ou um botão do perfil aberto.
type profileRow struct{ item, choice int }

func (a *App) profileRows() []profileRow {
	var out []profileRow
	for i, it := range a.cat.items {
		out = append(out, profileRow{i, -1})
		if a.cat.open == i+1 {
			for c := range it.Choices {
				out = append(out, profileRow{i, c})
			}
		}
	}
	return out
}

func (a *App) viewProfiles(top int) []string {
	p := &page{}
	if a.ID() == "store" && a.Tools != nil { // os Perfis são um segmento da Loja
		a.segments(p)
	}
	w := a.W - 6
	rows := a.profileRows()
	for n := 0; n < len(rows); n++ {
		row := rows[n]
		id, on := "item:"+strconv.Itoa(n), n == a.cat.cursor
		it := a.cat.items[row.item]
		if row.choice >= 0 { // os botões do perfil aberto vão num bloco só: aparecem juntos
			var labels []string
			first, focus := n, -1
			for ; n < len(rows) && rows[n].choice >= 0; n++ {
				label := a.D.M(it.Choices[rows[n].choice].Key)
				if a.cat.confirm == n+1 {
					label = a.D.M("confirm", label)
				}
				if n == a.cat.cursor {
					focus = n - first
				}
				labels = append(labels, "[ "+label+" ]")
			}
			n--
			a.actionRows(p, first, focus, labels)
			continue
		}
		open := a.cat.open == row.item+1
		var lines []profileLine
		switch {
		case it.Group == "new":
			lines = []profileLine{{text: a.itemLabel(it)}}
		default:
			title := profileLine{text: a.itemLabel(it) + " ▸"}
			if open {
				title.text = a.itemLabel(it) + " ▾"
			}
			switch have := a.countInstalled(it.Pkgs); {
			case have == 0:
			case have == len(it.Pkgs):
				title.mark, title.color = "● ", "32"
			default:
				title.mark, title.color = "◐ ", "33"
			}
			lines = []profileLine{title}
			if open {
				for _, l := range wrap(it.Desc, w) {
					lines = append(lines, profileLine{text: l})
				}
				lines = append(lines, a.profileList(it.Pkgs, w)...)
			} else if it.Desc != "" && a.H >= 16 {
				lines = append(lines, profileLine{text: it.Desc})
			}
		}
		a.profileCard(p, id, on, lines)
	}
	return a.window(p, top)
}

// profileLine é uma linha da caixa do perfil: mark vai colorido antes do texto.
type profileLine struct{ mark, color, text string }

// profileCard desenha a caixa (sem borda em tela baixa). Cada pedaço é cortado antes
// de receber a cor, porque o corte conta os caracteres.
func (a *App) profileCard(p *page, id string, on bool, lines []profileLine) {
	boxed := a.H >= 16
	w := a.W - 2
	inner := w - 4
	border, title := "90", "37"
	if on {
		border, title = "36", "1;36"
	}
	body := make([]string, len(lines))
	for i, l := range lines {
		color := "2"
		if i == 0 {
			color = title
		}
		if l.mark == "" && l.color != "" {
			color = l.color
		}
		out, used := "", 0
		if l.mark != "" {
			out, used = a.Th.c(l.color, l.mark), cells(l.mark)
		}
		text := a.Th.label(l.text)
		if !boxed && i == 0 && on {
			color = "7"
		}
		body[i] = out + a.Th.c(color, fill(text, inner-used))
	}
	if boxed {
		body = prefix(a.Th.frameBox(w, "", border, body))
	} else {
		for i := range body {
			body[i] = "  " + body[i]
		}
	}
	b := block{focus: on, lines: body}
	for y := range b.lines {
		b.zones = append(b.zones, zone{1, 1 + w, y, id})
	}
	p.add(b)
}

// countInstalled é quantos dos pacotes já estão instalados.
func (a *App) countInstalled(pkgs []string) int {
	n := 0
	for _, pkg := range pkgs {
		if a.installedPkg(pkg) {
			n++
		}
	}
	return n
}

func (a *App) installedPkg(pkg string) bool {
	if a.cat.installed != nil {
		return a.cat.installed[pkg]
	}
	return a.Tools != nil && a.Tools.Installed[pkg]
}

// profileList são os pacotes do perfil: um por linha, bolinha cheia e verde se já instalado.
func (a *App) profileList(pkgs []string, w int) []profileLine {
	var lines []profileLine
	for _, pkg := range pkgs {
		if a.installedPkg(pkg) {
			lines = append(lines, profileLine{mark: "● ", color: "32", text: pkg})
			continue
		}
		lines = append(lines, profileLine{mark: "○ ", color: "90", text: pkg})
	}
	return lines
}

func (a *App) chooseProfile(n int) Action {
	rows := a.profileRows()
	if n < 0 || n >= len(rows) {
		return ActNone
	}
	p, row := &a.cat, rows[n]
	p.cursor = n
	it := p.items[row.item]
	switch {
	case row.choice >= 0:
		if !it.Choices[row.choice].Safe && p.confirm != n+1 {
			p.confirm = n + 1
			return ActNone
		}
		a.Run = it.Choices[row.choice]
		return ActRun
	case it.Group == "new":
		a.Run = it.Choices[0]
		return ActRun
	}
	p.confirm = 0
	// antes dele fica tudo fechado, então a linha do perfil é o próprio índice
	if p.open == row.item+1 {
		p.open, p.cursor = 0, row.item
	} else { // o destaque vai ao primeiro botão, para ele aparecer na tela
		p.open, p.cursor = row.item+1, row.item+min(len(it.Choices), 1)
	}
	return ActNone
}

// actionRows são os botões do perfil aberto, um por linha; focus é o destacado (-1 = nenhum).
func (a *App) actionRows(p *page, first, focus int, labels []string) {
	b := block{focus: focus >= 0}
	for y, label := range labels {
		line := " " + clip(label, a.W-5) + " "
		b.zones = append(b.zones, zone{3, 3 + cells(line), y, "item:" + strconv.Itoa(first+y)})
		if y == focus {
			line = a.Th.c("7", line)
		}
		b.lines = append(b.lines, "   "+line)
	}
	p.add(b)
}
