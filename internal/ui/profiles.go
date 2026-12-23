package ui

import (
	"strconv"
	"strings"
)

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
		var text []string
		switch {
		case it.Group == "new":
			text = []string{a.itemLabel(it)}
		case a.cat.open != row.item+1:
			text = []string{a.itemLabel(it) + " ▸"}
			if it.Desc != "" && a.H >= 16 {
				text = append(text, it.Desc)
			}
		default:
			text = []string{a.itemLabel(it) + " ▾"}
			if it.Desc != "" {
				text = append(text, wrap(it.Desc, w)...)
			}
			text = append(text, a.profileList(it.Pkgs, w)...)
		}
		if a.H >= 16 {
			a.card(p, id, on, text...)
		} else {
			a.lineRows(p, id, on, text)
		}
	}
	return a.window(p, top)
}

// profileList são os pacotes do perfil, lado a lado; ✔ marca os já instalados.
func (a *App) profileList(pkgs []string, w int) []string {
	var lines []string
	line := ""
	for _, pkg := range pkgs {
		mark := "○ "
		if a.Tools != nil && a.Tools.Installed[pkg] {
			mark = "✔ "
		}
		item := mark + pkg
		if line != "" && cells(line)+2+cells(item) > w {
			lines, line = append(lines, line), ""
		}
		if line != "" {
			line += "  "
		}
		line += item
	}
	if strings.TrimSpace(line) != "" {
		lines = append(lines, line)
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

// lineRows é o item sem caixa, para tela baixa.
func (a *App) lineRows(p *page, id string, on bool, text []string) {
	b := block{focus: on}
	for y, t := range text {
		line := " " + clip(a.Th.label(t), a.W-3) + " "
		b.zones = append(b.zones, zone{1, 1 + cells(line), y, id})
		if y == 0 && on {
			line = a.Th.c("7", line)
		}
		b.lines = append(b.lines, " "+line)
	}
	p.add(b)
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
