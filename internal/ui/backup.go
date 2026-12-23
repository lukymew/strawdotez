package ui

import (
	"strconv"
	"strings"

	"github.com/lukymew/strawdotez/internal/app"
)

// Backups é o que a aba Backup precisa (feito por app.Backups).
type Backups interface {
	List() ([]app.Backup, error)
	Create() (bool, error)
	Restore(id string) error
	Remove(id string) error
	Contents(id string) ([]app.BackupFile, error)
	Diff(id, name string) ([]app.DiffRow, error)
	Lines(id, name string) ([]string, error)
}

// backupPane é o estado da aba Backup. Os itens do destaque são: 0 = criar; depois,
// para cada cópia, Restaurar, Limpar e Ver arquivos.
type backupPane struct {
	before  int // destaque de antes do 1º toque, para o Cancelar
	list    []app.Backup
	cursor  int
	confirm int // item esperando o 2º toque (0 = nenhum)
	msg     string
	shown   string           // cópia com a lista de arquivos aberta
	files   []app.BackupFile // os arquivos dela
	file    int              // destaque num arquivo da lista: 1 é o primeiro; 0, nenhum
	open    string           // arquivo aberto
	rows    []app.DiffRow    // as diferenças dele (se mudou)
	text    []string         // o texto guardado, para a aba Conteúdo
	whole   bool             // arquivo mudado aberto na aba Conteúdo (e não em Mudanças)
}

func (a *App) reloadBackups() {
	list, err := a.Backups.List()
	if err != nil {
		a.bkp.msg = a.D.M("bkp_fail", err.Error())
	}
	a.bkp.list = list
}

// closeFiles fecha a lista de arquivos (e as diferenças).
func (p *backupPane) closeFiles() {
	p.shown, p.files, p.file = "", nil, 0
	p.open, p.rows, p.text, p.whole = "", nil, nil, false
}

// done mostra o resultado de uma ação e relê a lista.
func (a *App) done(err error, ok string) {
	a.bkp.closeFiles() // a comparação ficaria velha
	a.bkp.msg = a.D.M(ok)
	if err != nil {
		a.bkp.msg = a.D.M("bkp_fail", err.Error())
	}
	a.reloadBackups()
	a.bkp.cursor = min(a.bkp.cursor, 3*len(a.bkp.list))
}

// chooseBackup age sobre o item. Restaurar e Limpar pedem um segundo toque.
func (a *App) chooseBackup(i int) {
	p := &a.bkp
	before := p.cursor
	p.cursor, p.file = i, 0
	if i == 0 {
		p.confirm = 0
		created, err := a.Backups.Create()
		if created {
			a.done(err, "bkp_created")
		} else {
			a.done(err, "bkp_same")
		}
		return
	}
	n, kind := (i-1)/3, (i-1)%3
	if p.cancels(i) {
		p.cancel()
		return
	}
	if n >= len(p.list) {
		return
	}
	if kind == 2 { // só lê: não pede confirmação
		p.confirm = 0
		a.toggleFiles(p.list[n].ID)
		return
	}
	restore := kind == 0
	if p.confirm != i {
		if p.confirm == 0 {
			p.before = before
		}
		p.confirm, p.msg = i, a.D.M("bkp_delete_confirm")
		if restore {
			p.msg = a.D.M("bkp_confirm")
		}
		return
	}
	p.confirm = 0
	if restore {
		a.done(a.Backups.Restore(p.list[n].ID), "bkp_restored")
		p.cursor = 0
		return
	}
	a.done(a.Backups.Remove(p.list[n].ID), "bkp_deleted")
}

// updateBackup: com a lista aberta, o destaque passa também pelos arquivos,
// entre "Ver arquivos" e a cópia seguinte.
func (a *App) updateBackup(k Key) {
	p := &a.bkp
	view := 0 // o botão da lista aberta
	for n, bk := range p.list {
		if bk.ID == p.shown {
			view = 3*n + 3
		}
	}
	switch k.Kind {
	case KUp, KWheelUp:
		switch {
		case p.file > 0:
			p.file--
		case view > 0 && p.cursor == view+1 && len(p.files) > 0:
			p.cursor, p.file = view, len(p.files)
		default:
			p.cursor = max(p.cursor-1, 0)
		}
		p.confirm = 0
	case KDown, KTab, KWheelDown:
		switch {
		case view > 0 && p.cursor == view && p.file < len(p.files):
			p.file++
		case p.cursor < 3*len(p.list):
			p.cursor, p.file = p.cursor+1, 0
		}
		p.confirm = 0
	case KEnter, KSpace:
		if p.file > 0 && p.file <= len(p.files) {
			f := p.files[p.file-1]
			if k.Kind == KSpace && p.open == f.Name && f.State == app.Changed {
				a.showWhole(!p.whole) // Espaço troca de aba; Enter abre e fecha
				return
			}
			a.openFile(f)
			return
		}
		a.chooseBackup(p.cursor)
	}
}

// toggleFiles abre ou fecha a lista de arquivos de uma cópia.
func (a *App) toggleFiles(id string) {
	p := &a.bkp
	if p.shown == id {
		p.closeFiles()
		return
	}
	files, err := a.Backups.Contents(id)
	if err != nil {
		p.msg = a.D.M("bkp_fail", err.Error())
		return
	}
	p.closeFiles()
	p.shown, p.files = id, files
}

// fileBlocks lista os arquivos da cópia, dizendo antes quantos estão diferentes agora.
// A linha inteira abre o arquivo; a seta no fim mostra que dá para tocar.
func (a *App) fileBlocks(p *page, w int, line func(code, s string) string, side func(string) string) {
	n := 0
	for _, f := range a.bkp.files {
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
	for i, f := range a.bkp.files {
		open := a.bkp.open == f.Name
		color, mark, arrow := "37", "  ", " ▸"
		switch f.State {
		case app.Changed:
			color, mark = "33", "● "
		case app.Missing:
			color, mark = "31", "✖ "
		}
		if open {
			arrow = " ▾"
		}
		b := block{focus: a.bkp.file == i+1}
		if b.focus {
			color = "1;36"
		}
		b.lines = []string{line(color, mark+a.fileLine(f, w-4)+arrow)}
		b.zones = []zone{{1, a.W - 1, 0, "bkpfile:" + strconv.Itoa(i)}}
		p.add(b)
		if !open {
			continue
		}
		switch f.State {
		case app.Changed:
			p.add(a.fileTabs(w, side))
		case app.Missing:
			p.text(line("31", a.D.M("bkp_missing")))
		}
		if f.State == app.Changed && !a.bkp.whole {
			p.text(a.diffView(w, side)...)
		} else {
			p.text(a.textView(w, side)...)
		}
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

// cancel desfaz a espera do 2º toque; o destaque volta para onde estava.
func (p *backupPane) cancel() {
	p.cursor, p.confirm, p.msg = p.before, 0, ""
}

// cancels diz se o item i é o vizinho do botão que espera o 2º toque: ele vira "Cancelar".
func (p *backupPane) cancels(i int) bool {
	c := p.confirm
	return c > 0 && i > 0 && i != c && (i-1)/3 == (c-1)/3 && (i-1)%3 < 2 && (c-1)%3 < 2
}

// backupButton é a célula do item i; esperando o 2º toque, vira "Confirmar".
func (a *App) backupButton(i int, text, color string) cfgCell {
	if a.bkp.confirm == i {
		text, color = "⚠ "+a.D.M("bkp_sure"), "33"
	} else if a.bkp.cancels(i) {
		text, color = a.D.M("cancel"), "32"
	}
	return cfgCell{"bkp:" + strconv.Itoa(i), text, color}
}

// viewBackup monta a aba como no protótipo: o resumo, o botão de criar e uma caixa
// por cópia, com Restaurar e Limpar.
func (a *App) viewBackup(top int) []string {
	b := &a.bkp
	p := &page{}
	w := a.W - 2
	focused := "bkp:" + strconv.Itoa(b.cursor)
	if b.file > 0 {
		focused = ""
	}

	var about []string
	for _, l := range wrap(a.D.M("bkp_hint"), w-4) {
		about = append(about, a.Th.c("2", fill(l, w-4)))
	}
	if b.msg != "" {
		for _, l := range wrap(b.msg, w-4) {
			about = append(about, a.Th.c("33", fill(l, w-4)))
		}
	}
	p.add(block{lines: a.panel("💾 "+a.D.M("bkp_title", len(b.list)), about)})
	p.add(a.configRow([]cfgCell{{"bkp:0", "➕ " + a.D.M("bkp_create"), "32"}}, []int{w}, focused, ""))

	if len(b.list) == 0 {
		a.hint(p, a.D.M("bkp_none"))
	}
	edge := a.Th.c("90", "│")
	side := func(s string) string { return " " + edge + " " + s + " " + edge }
	line := func(code, s string) string { return side(a.Th.c(code, fill(s, w-4))) }
	for n, bk := range b.list {
		restore, remove, view := 3*n+1, 3*n+2, 3*n+3
		name := a.Th.label("💾 ") + app.LocalTime(bk.When).Format("02/01/2006  15:04")
		tag := ""
		if n == 0 {
			tag = a.D.M("bkp_latest")
		}
		if gap := w - 4 - cells(name) - cells(tag); tag != "" && gap > 0 {
			name += strings.Repeat(" ", gap) + tag
		}
		title := "1;37"
		if b.cursor == restore || b.cursor == remove || b.cursor == view {
			title = "1;36"
		}
		p.add(block{lines: []string{
			" " + a.Th.c("90", "╭"+strings.Repeat("─", w-2)+"╮"),
			line(title, name),
			line("2", a.D.M("bkp_files", bk.Files)),
		}})
		half := (w - 4) / 2
		p.add(a.configRow([]cfgCell{
			a.backupButton(restore, "↺ "+a.D.M("bkp_do_restore"), "37"),
			a.backupButton(remove, "✖ "+a.D.M("bkp_delete"), "31"),
		}, []int{half, w - 4 - half}, focused, "│"))
		key, open := "bkp_view", b.shown == bk.ID
		if open {
			key = "bkp_hide"
		}
		row := a.configRow([]cfgCell{{"bkp:" + strconv.Itoa(view), a.D.M(key), "36"}}, []int{w - 4}, focused, "│")
		if b.file > 0 { // o destaque está num arquivo, não no botão
			row.focus = false
		}
		p.add(row)
		if open {
			a.fileBlocks(p, w-4, line, side)
		}
		p.text(" " + a.Th.c("90", "╰"+strings.Repeat("─", w-2)+"╯"))
	}
	return a.window(p, top)
}
