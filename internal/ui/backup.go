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
}

// backupPane é o estado da aba Backup. Os itens do destaque são: 0 = criar; depois,
// para cada cópia, Restaurar, Limpar e Ver arquivos.
type backupPane struct {
	list    []app.Backup
	cursor  int
	confirm int // item esperando o 2º toque (0 = nenhum)
	msg     string
	shown   string           // cópia com a lista de arquivos aberta
	files   []app.BackupFile // os arquivos dela
}

func (a *App) reloadBackups() {
	list, err := a.Backups.List()
	if err != nil {
		a.bkp.msg = a.D.M("bkp_fail", err.Error())
	}
	a.bkp.list = list
}

// done mostra o resultado de uma ação e relê a lista.
func (a *App) done(err error, ok string) {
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
	p.cursor = i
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

func (a *App) updateBackup(k Key) {
	switch k.Kind {
	case KUp, KWheelUp:
		a.bkp.cursor = max(a.bkp.cursor-1, 0)
		a.bkp.confirm = 0
	case KDown, KTab, KWheelDown:
		a.bkp.cursor = min(a.bkp.cursor+1, 3*len(a.bkp.list))
		a.bkp.confirm = 0
	case KEnter, KSpace:
		a.chooseBackup(a.bkp.cursor)
	}
}

// toggleFiles abre ou fecha a lista de arquivos de uma cópia.
func (a *App) toggleFiles(id string) {
	p := &a.bkp
	if p.shown == id {
		p.shown, p.files = "", nil
		return
	}
	files, err := a.Backups.Contents(id)
	if err != nil {
		p.msg = a.D.M("bkp_fail", err.Error())
		return
	}
	p.shown, p.files = id, files
}

// changedLines lista os arquivos da cópia, dizendo antes quantos estão diferentes agora.
func (a *App) changedLines(files []app.BackupFile, w int, line func(code, s string) string) []string {
	n := 0
	for _, f := range files {
		if f.State != app.Same {
			n++
		}
	}
	code, summary := "32", a.D.M("bkp_nothing_changed")
	if n > 0 {
		code, summary = "33", a.D.M("bkp_changed_n", n)
	}
	var out []string
	for _, l := range wrap(summary, w) {
		out = append(out, line(code, l))
	}
	for _, f := range files {
		switch f.State {
		case app.Changed:
			out = append(out, line("33", a.fileLine(f, w)), line("33", "  ● "+a.D.M("bkp_changed")))
		case app.Missing:
			out = append(out, line("31", a.fileLine(f, w)), line("31", "  ✖ "+a.D.M("bkp_missing")))
		default:
			out = append(out, line("2", a.fileLine(f, w)))
		}
	}
	return out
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

// backupButton é a célula do item i; esperando o 2º toque, vira "Confirmar".
func (a *App) backupButton(i int, text, color string) cfgCell {
	if a.bkp.confirm == i {
		text, color = "⚠ "+a.D.M("bkp_sure"), "33"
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
	side := a.Th.c("90", "│")
	line := func(code, s string) string {
		return " " + side + " " + a.Th.c(code, fill(s, w-4)) + " " + side
	}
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
		if open { // no mesmo bloco do botão, para a lista aparecer junto
			row.lines = append(row.lines, a.changedLines(b.files, w-4, line)...)
		}
		p.add(row)
		p.text(" " + a.Th.c("90", "╰"+strings.Repeat("─", w-2)+"╯"))
	}
	return a.window(p, top)
}
