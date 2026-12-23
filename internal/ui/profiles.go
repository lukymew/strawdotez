package ui

import (
	"strconv"

	"github.com/lukymew/strawdotez/internal/app"
)

// Os Perfis não trocam de tela: tocar num deles abre ali mesmo o que ele instala.

// profileRow é uma parada do destaque: um perfil (choice e pkg -1), um botão do perfil
// aberto, um pacote dele ou o botão de instalar o pacote aberto.
type profileRow struct {
	item, choice, pkg int
	install           bool
}

func (a *App) profileRows() []profileRow {
	var out []profileRow
	for i, it := range a.cat.items {
		out = append(out, profileRow{item: i, choice: -1, pkg: -1})
		if a.cat.open != i+1 {
			continue
		}
		for c := range it.Choices {
			out = append(out, profileRow{item: i, choice: c, pkg: -1})
		}
		for k, pkg := range it.Pkgs {
			out = append(out, profileRow{item: i, choice: -1, pkg: k})
			if pkg == a.cat.pkg && !a.installedPkg(pkg) {
				out = append(out, profileRow{item: i, choice: -1, pkg: k, install: true})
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
		if row.pkg >= 0 {
			a.packageRow(p, n, it.Pkgs[row.pkg], row.install)
			continue
		}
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
				title.mark, title.color = "✔ ", "32"
			default:
				title.mark, title.color = "◐ ", "33"
			}
			lines = []profileLine{title}
			if open {
				for _, l := range wrap(it.Desc, w) {
					lines = append(lines, profileLine{text: l})
				}
			} else if it.Desc != "" && a.H >= 16 {
				lines = append(lines, profileLine{text: it.Desc})
			}
		}
		a.profileCard(p, id, on, lines)
	}
	return a.window(p, top)
}

// packageRow é um pacote do perfil aberto: tocar mostra o que ele é e, se faltar,
// o botão de instalar só ele.
func (a *App) packageRow(p *page, n int, pkg string, install bool) {
	on := n == a.cat.cursor
	var lines []string
	if install {
		label := a.D.M("pkg_install", pkg)
		if a.cat.confirm == n+1 {
			label = a.D.M("confirm", label)
		}
		line := clip("[ "+label+" ]", a.W-8)
		color := "32"
		if on {
			color = "7;32"
		}
		lines = []string{"     " + a.Th.c(color, line)}
	} else {
		mark, color, arrow := "○ ", "90", " ▸"
		if a.installedPkg(pkg) {
			mark, color = "✔ ", "32"
		}
		if pkg == a.cat.pkg {
			arrow = " ▾"
		}
		name := fill(pkg+arrow, a.W-6)
		if on {
			name = a.Th.c("7", name)
		}
		lines = []string{"  " + a.Th.c(color, mark) + name}
		if pkg == a.cat.pkg {
			info := a.pkgInfo(pkg)
			if a.installedPkg(pkg) {
				info += " · " + a.D.M("pkg_have")
			}
			for _, l := range wrap(info, a.W-8) {
				lines = append(lines, "     "+a.Th.c("2", a.Th.label(l)))
			}
		}
	}
	b := block{focus: on, lines: lines}
	for y := range lines {
		b.zones = append(b.zones, zone{1, a.W - 1, y, "item:" + strconv.Itoa(n)})
	}
	p.add(b)
}

// pkgInfo é a descrição do pacote no catálogo da Loja.
func (a *App) pkgInfo(pkg string) string {
	if a.Tools != nil {
		for _, e := range a.Tools.All {
			if e.Pkg == pkg {
				return e.Label()
			}
		}
	}
	return a.D.M("pkg_noinfo")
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

func (a *App) chooseProfile(n int) Action {
	rows := a.profileRows()
	if n < 0 || n >= len(rows) {
		return ActNone
	}
	p, row := &a.cat, rows[n]
	p.cursor = n
	it := p.items[row.item]
	switch {
	case row.install:
		if p.confirm != n+1 {
			p.confirm = n + 1
			return ActNone
		}
		pkg := it.Pkgs[row.pkg]
		a.Run = app.Choice{Key: "do_install", Pkgs: []string{pkg}}
		return ActRun
	case row.pkg >= 0:
		a.togglePkg(it.Pkgs[row.pkg])
		return ActNone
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
	p.confirm, p.pkg = 0, ""
	// antes dele fica tudo fechado, então a linha do perfil é o próprio índice
	if p.open == row.item+1 {
		p.open, p.cursor = 0, row.item
	} else { // o destaque vai ao primeiro botão, para ele aparecer na tela
		p.open, p.cursor = row.item+1, row.item+min(len(it.Choices), 1)
	}
	return ActNone
}

// togglePkg abre ou fecha um pacote e deixa o destaque nele.
func (a *App) togglePkg(pkg string) {
	p := &a.cat
	if p.pkg == pkg {
		p.pkg = ""
	} else {
		p.pkg = pkg
	}
	p.confirm = 0
	for n, r := range a.profileRows() {
		if r.pkg >= 0 && !r.install && p.items[r.item].Pkgs[r.pkg] == pkg {
			p.cursor = n
		}
	}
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
