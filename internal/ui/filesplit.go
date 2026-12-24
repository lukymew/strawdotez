package ui

import (
	"strconv"
	"strings"
)

// Em tela larga (tablet deitado), as abas de arquivos ficam em duas colunas: a lista
// à esquerda e o arquivo à direita.

func (a *App) splitFiles() bool { return isFiles(a.ID()) && a.sub == "" && a.W >= splitWidth }

func (a *App) viewFilesSplit(top int) []string {
	f := &a.files
	full, lw := a.W, a.listWidth()
	a.followFiles()
	a.W = lw
	p := &page{}
	a.fileListPage(p)
	left := a.window(p, top)
	a.W = full - lw - 1
	right := a.codePane(top, &f.peek)
	a.W = full
	return columns(left, right, lw+1)
}

// followFiles mostra na direita o que está destacado na lista.
func (a *App) followFiles() {
	f := &a.files
	rows := a.fileRows()
	if f.cursor >= len(rows) {
		return
	}
	id := rows[f.cursor].id
	if id == f.followed {
		return
	}
	f.followed = id
	if a.confirm == "keep" {
		a.confirm = "" // a confirmação era de outro arquivo
	}
	kind, arg, _ := strings.Cut(id, ":")
	switch kind {
	case "file", "new":
		a.openRow(kind, arg)
	case "mark":
		text, err := a.Repo.Diff(arg)
		if err == nil && strings.TrimSpace(text) == "" {
			text, err = a.Repo.Content(arg)
		}
		a.showText(arg, text, err)
		f.file, f.keep, f.note = "", "", ""
	case "dir":
		var names []string
		for _, x := range f.list {
			if folderOf(x.Path) == arg {
				names = append(names, "~/"+x.Path)
			}
		}
		a.showText(arg, strings.Join(names, "\n"), nil)
		f.file, f.keep, f.note = "", "", ""
	default:
		f.open, f.text, f.file, f.keep, f.note = "", nil, "", "", ""
	}
}

// codePane é a metade da direita: o que der para fazer em cima e o arquivo numa caixa
// que ocupa o resto da altura. A caixa fica parada; o texto rola dentro dela.
func (a *App) codePane(top int, off *int) []string {
	f := &a.files
	rows := max(a.bottom()-a.reserve-top, 3)
	if f.open == "" {
		head := &page{}
		a.hint(head, a.D.M("files_pick"))
		return a.pane(head, top, off)
	}
	head := &page{}
	a.keepButtons(head)
	zero := 0
	out := a.pane(head, top, &zero)

	w := a.W - 5 // margem e, de cada lado, borda e folga
	diff := isDiff(f.text)
	var body []string
	for i, l := range f.text {
		l = noWideEmoji(l)
		if diff {
			body = append(body, a.codeLine(clip(l, w), true))
			continue
		}
		width := cells(strconv.Itoa(i+1) + " ")
		for _, part := range numbered("", i+1, l, w) {
			r := []rune(part)
			n := min(width, len(r))
			body = append(body, a.Th.c("90", string(r[:n]))+a.Th.highlight(string(r[n:])))
		}
	}
	high := max(rows-len(out)-2, 1)
	*off = min(max(*off, 0), max(len(body)-high, 0))
	title := clip(f.open, a.W-7)
	edge := a.Th.c("36", "│")
	out = append(out, " "+a.Th.c("36", "╭─")+a.Th.c("1;36", " "+title+" ")+
		a.Th.c("36", strings.Repeat("─", max(a.W-6-cells(title), 0))+"╮"))
	for i := range high {
		line := ""
		if *off+i < len(body) {
			line = body[*off+i]
		}
		out = append(out, " "+edge+" "+line+strings.Repeat(" ", max(w-shown(line), 0))+" "+edge)
	}
	return append(out, " "+a.Th.c("36", "╰"+strings.Repeat("─", a.W-3)+"╯"))
}

// pane mostra a coluna da direita a partir de *off; os toques valem na posição dela.
func (a *App) pane(p *page, top int, off *int) []string {
	rows := max(a.bottom()-a.reserve-top, 1)
	var all []string
	var zones []zone
	for _, b := range p.blocks {
		for _, z := range b.zones {
			z.y += len(all)
			zones = append(zones, z)
		}
		all = append(all, b.lines...)
	}
	*off = min(max(*off, 0), max(len(all)-rows, 0))
	x := a.listWidth() + 1
	for _, z := range zones {
		if y := z.y - *off; y >= 0 && y < rows {
			z.y, z.x0, z.x1 = top+y, z.x0+x, z.x1+x
			a.zones = append(a.zones, z)
		}
	}
	return all[*off:min(*off+rows, len(all))]
}

// splitKey: o destaque anda sempre na lista; sobre o arquivo, o dedo rola o texto.
func (a *App) splitKey(k Key) Action {
	f := &a.files
	rows := a.fileRows()
	switch k.Kind {
	case KWheelUp, KWheelDown:
		if k.X > a.listWidth() {
			step := 3
			if k.Kind == KWheelUp {
				step = -3
			}
			f.peek = max(f.peek+step, 0)
			return ActNone
		}
		a.swipe(&f.cursor, len(rows), k)
	case KUp:
		f.cursor, a.free = max(f.cursor-1, 0), false
	case KDown, KTab:
		f.cursor, a.free = min(f.cursor+1, max(len(rows)-1, 0)), false
	case KEnter, KSpace:
		if f.cursor >= len(rows) {
			return ActNone
		}
		if f.open != "" && f.keep != "" && rows[f.cursor].id == "file:"+f.file {
			return a.filesTap("keep:")
		}
		return a.filesTap(rows[f.cursor].id)
	case KRune:
		if a.ID() == "sync" && k.R == 'a' {
			return a.filesTap("syncapply")
		}
		if a.ID() == "sync" && k.R == 'd' {
			return a.filesTap("syncdiff")
		}
	}
	return ActNone
}
