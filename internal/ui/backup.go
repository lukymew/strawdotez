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
}

// backupPane é o estado da aba Backup. Os itens do destaque são: 0 = criar; depois,
// para cada cópia, Restaurar (ímpar) e Limpar (par).
type backupPane struct {
	list    []app.Backup
	cursor  int
	confirm int // item esperando o 2º toque (0 = nenhum)
	msg     string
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
	a.bkp.cursor = min(a.bkp.cursor, 2*len(a.bkp.list))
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
	n, restore := (i-1)/2, i%2 == 1
	if n >= len(p.list) {
		return
	}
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
		a.bkp.cursor = min(a.bkp.cursor+1, 2*len(a.bkp.list))
		a.bkp.confirm = 0
	case KEnter, KSpace:
		a.chooseBackup(a.bkp.cursor)
	}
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
		restore, remove := 2*n+1, 2*n+2
		name := a.Th.label("💾 ") + app.LocalTime(bk.When).Format("02/01/2006  15:04")
		tag := ""
		if n == 0 {
			tag = a.D.M("bkp_latest")
		}
		if gap := w - 4 - cells(name) - cells(tag); tag != "" && gap > 0 {
			name += strings.Repeat(" ", gap) + tag
		}
		title := "1;37"
		if b.cursor == restore || b.cursor == remove {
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
		p.text(" " + a.Th.c("90", "╰"+strings.Repeat("─", w-2)+"╯"))
	}
	return a.window(p, top)
}
