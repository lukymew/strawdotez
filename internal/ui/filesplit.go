package ui

// Em tela larga (tablet deitado), as abas de arquivos ficam em duas colunas: a lista
// à esquerda e o arquivo à direita.

func (a *App) splitFiles() bool { return isFiles(a.ID()) && a.sub == "" && a.W >= splitWidth }

func (a *App) viewFilesSplit(top int) []string {
	f := &a.files
	full, lw := a.W, a.listWidth()
	a.W = lw
	p := &page{}
	a.fileListPage(p)
	left := a.window(p, top)
	a.W = full - lw - 1
	d := &page{}
	if f.open != "" {
		a.viewDetail(d)
	} else {
		a.hint(d, a.D.M("files_pick"))
	}
	right := a.pane(d, top, &f.peek)
	a.W = full
	return columns(left, right, lw+1)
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
