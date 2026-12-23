package ui

// A lista de arquivos de uma cópia: as pastas abrem e fecham ali mesmo; em tela larga
// (tablet) o arquivo destacado aparece ao lado.

import (
	"path"
	"strconv"
	"strings"

	"github.com/lukymew/strawdotez/internal/app"
)

const splitWidth = 80 // a partir desta largura, lista de um lado e prévia do outro

// treeRow é uma linha da lista: uma pasta (file < 0) ou um arquivo.
type treeRow struct {
	dir  string // pasta da linha ("" na raiz)
	file int
}

func dirOf(name string) string {
	if d := path.Dir(name); d != "." {
		return d
	}
	return ""
}

// changed conta os arquivos da pasta que não estão iguais à cópia.
func (p *backupPane) changed(dir string) int {
	n := 0
	for _, f := range p.files {
		if dirOf(f.Name) == dir && f.State != app.Same {
			n++
		}
	}
	return n
}

// dirOpen: a pasta com mudança começa aberta; o resto, fechada.
func (p *backupPane) dirOpen(dir string) bool {
	if open, ok := p.dirs[dir]; ok {
		return open
	}
	return p.changed(dir) > 0
}

func (p *backupPane) toggleDir(dir string) {
	if p.dirs == nil {
		p.dirs = map[string]bool{}
	}
	p.dirs[dir] = !p.dirOpen(dir)
}

// tree são as linhas visíveis: as pastas com os arquivos e depois os da raiz.
func (p *backupPane) tree() []treeRow {
	var dirs []string
	inside := map[string][]int{}
	for i, f := range p.files {
		d := dirOf(f.Name)
		if _, ok := inside[d]; !ok && d != "" {
			dirs = append(dirs, d)
		}
		inside[d] = append(inside[d], i)
	}
	var out []treeRow
	for _, d := range dirs {
		out = append(out, treeRow{d, -1})
		if p.dirOpen(d) {
			for _, i := range inside[d] {
				out = append(out, treeRow{d, i})
			}
		}
	}
	for _, i := range inside[""] {
		out = append(out, treeRow{"", i})
	}
	return out
}

// split diz se a aba está em duas colunas.
func (a *App) split() bool { return a.ID() == "backup" && a.bkp.shown != "" && a.W >= splitWidth }

func (a *App) listWidth() int { return min(max(a.W*2/5, 36), 48) }

// follow: em tela larga, a prévia acompanha o destaque.
func (a *App) follow() {
	p := &a.bkp
	rows := p.tree()
	if !a.split() || p.file < 1 || p.file > len(rows) || rows[p.file-1].file < 0 {
		return
	}
	if f := p.files[rows[p.file-1].file]; p.open != f.Name {
		a.openFile(f)
	}
}

// tapRow trata o toque numa linha da lista.
func (a *App) tapRow(i int) {
	p := &a.bkp
	a.free, p.confirm = true, 0 // o toque não move a tela
	rows := p.tree()
	if i < 0 || i >= len(rows) {
		return
	}
	p.cursor, p.file = p.viewItem(), i+1
	if rows[i].file < 0 {
		p.toggleDir(rows[i].dir)
		return
	}
	if f := p.files[rows[i].file]; !a.split() || p.open != f.Name {
		a.openFile(f) // na tela estreita, o segundo toque fecha
	}
}

// swipeFiles: deslizando na lista, o dedo leva o destaque de um arquivo para o outro
// (nas pontas, a tela rola). Sobre a prévia, rola a prévia. Com o arquivo aberto na
// própria lista (tela estreita), o dedo só rola, para dar para ler.
func (a *App) swipeFiles(k Key) bool {
	p := &a.bkp
	step := 1
	if k.Kind == KWheelUp {
		step = -1
	}
	if a.split() && k.X > a.listWidth() {
		p.peek = max(p.peek+3*step, 0)
		return true
	}
	if p.file == 0 || !a.split() && p.open != "" {
		return false
	}
	next := p.file + step
	if next < 1 || next > len(p.tree()) {
		return false
	}
	p.file, a.free = next, false
	a.follow()
	return true
}

// boxLines faz as linhas de dentro de uma caixa de w colunas.
func (a *App) boxLines(w int) (side func(string) string, line func(code, s string) string) {
	edge := a.Th.c("90", "│")
	side = func(s string) string { return " " + edge + " " + s + " " + edge }
	line = func(code, s string) string { return side(a.Th.c(code, fill(s, w))) }
	return side, line
}

// fileBlocks lista os arquivos da cópia, dizendo antes quantos estão diferentes agora.
// Na tela estreita o arquivo aberto aparece embaixo da linha dele.
func (a *App) fileBlocks(p *page, w int, line func(code, s string) string, side func(string) string, wide bool) {
	b := &a.bkp
	n := 0
	for _, f := range b.files {
		if f.State != app.Same {
			n++
		}
	}
	code, summary := "32", a.D.M("bkp_nothing_changed")
	if n > 0 {
		code, summary = "33", a.D.M("bkp_changed_n", n)
	}
	for _, l := range wrap(summary, w) {
		p.text(line(code, l))
	}
	for i, row := range b.tree() {
		var text, color string
		open := false
		if row.file < 0 {
			sign, info := "+ ", ""
			if b.dirOpen(row.dir) {
				sign = "- "
			}
			color = "36"
			if c := b.changed(row.dir); c > 0 {
				color, info = "33", a.D.M("bkp_folder_changed", c)
			}
			text = fill(sign+row.dir+"/", max(w-cells(info)-1, 0)) + " " + info
		} else {
			f := b.files[row.file]
			open = b.open == f.Name
			mark, arrow, indent := "  ", " ▸", ""
			color = "37"
			switch f.State {
			case app.Changed:
				color, mark = "33", "● "
			case app.Missing:
				color, mark = "31", "✖ "
			}
			if open && !wide {
				arrow = " ▾"
			}
			if row.dir != "" {
				indent, f.Name = "  ", path.Base(f.Name)
			}
			text = indent + mark + a.fileLine(f, w-4-len(indent)) + arrow
		}
		bl := block{focus: b.file == i+1}
		switch {
		case bl.focus:
			color = "7;36" // barra cheia: dá para ver em qual está
		case open:
			color = "1;36"
		}
		bl.lines = []string{line(color, text)}
		bl.zones = []zone{{1, a.W - 1, 0, "bkpfile:" + strconv.Itoa(i)}}
		p.add(bl)
		if open && !wide {
			a.fileContent(p, w, line, side, b.files[row.file])
		}
	}
}

// fileContent desenha o arquivo aberto: as abas (se mudou) e o texto.
func (a *App) fileContent(p *page, w int, line func(code, s string) string, side func(string) string, f app.BackupFile) {
	switch f.State {
	case app.Changed:
		if len(a.bkp.rows) > 0 {
			for _, l := range wrap(a.D.M("bkp_lines_changed", len(a.bkp.rows)), w) {
				p.text(line("1;33", l))
			}
		}
		p.add(a.fileTabs(w, side))
	case app.Missing:
		p.text(line("31", a.D.M("bkp_missing")))
	default:
		p.text(line("32", a.D.M("bkp_file_same")))
	}
	if f.State == app.Changed && !a.bkp.whole {
		p.text(a.diffView(w, side)...)
	} else {
		p.text(a.textView(w, side)...)
	}
}

// fileLine é o nome do arquivo com o tamanho e as linhas encostados à direita.
func (a *App) fileLine(f app.BackupFile, w int) string {
	info := sizeText(f.Size)
	if f.Lines >= 0 {
		info += " · " + a.D.M("bkp_lines", f.Lines)
	}
	room := max(w-cells(info)-1, 0)
	return fill(f.Name, room) + " " + info
}

// sizeText escreve o tamanho em B ou KB.
func sizeText(n int) string {
	switch {
	case n < 1024:
		return strconv.Itoa(n) + " B"
	case n < 10*1024:
		return strconv.FormatFloat(float64(n)/1024, 'f', 1, 64) + " KB"
	}
	return strconv.Itoa((n+512)/1024) + " KB"
}

// viewSplit junta a lista (à esquerda) e a prévia do arquivo destacado (à direita).
func (a *App) viewSplit(top int) []string {
	full := a.W
	left := a.listWidth()
	a.W, a.bkp.wide = left, true
	list := a.backupList(top)
	a.W, a.bkp.wide = full, false
	rows := max(a.bottom()-top, 1)
	for len(list) < rows {
		list = append(list, "")
	}
	return columns(list, a.preview(top, left, full-left, rows), left)
}

// preview desenha o arquivo aberto numa coluna de w, começando na coluna x da tela.
func (a *App) preview(top, x, w, rows int) []string {
	b := &a.bkp
	p := &page{}
	side, line := a.boxLines(w - 6)
	body := func(s string) { p.text(line("2", s)) }
	p.text(" " + a.Th.c("90", "╭"+strings.Repeat("─", w-4)+"╮"))
	found := false
	for _, f := range b.files {
		if f.Name != b.open {
			continue
		}
		found = true
		info := sizeText(f.Size)
		if f.Lines >= 0 {
			info += " · " + a.D.M("bkp_lines", f.Lines)
		}
		p.text(line("1;36", f.Name), line("2", info))
		a.fileContent(p, w-6, line, side, f)
	}
	if !found {
		for _, l := range wrap(a.D.M("bkp_pick"), w-6) {
			body(l)
		}
	}
	p.text(" " + a.Th.c("90", "╰"+strings.Repeat("─", w-4)+"╯"))

	var all []string
	var zones []zone
	for _, bl := range p.blocks {
		for _, z := range bl.zones {
			z.y += len(all)
			zones = append(zones, z)
		}
		all = append(all, bl.lines...)
	}
	b.peek = min(b.peek, max(len(all)-rows, 0))
	for _, z := range zones {
		if y := z.y - b.peek; y >= 0 && y < rows {
			z.y, z.x0, z.x1 = top+y, z.x0+x, z.x1+x
			a.zones = append(a.zones, z)
		}
	}
	return all[b.peek:min(b.peek+rows, len(all))]
}
