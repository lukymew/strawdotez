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
}

// backupPane é o estado da aba Backup.
type backupPane struct {
	list    []app.Backup
	cursor  int // 0 = criar; 1.. = backups
	confirm int // item esperando o 2º toque para restaurar (0 = nenhum)
	msg     string
}

func (a *App) reloadBackups() {
	list, err := a.Backups.List()
	if err != nil {
		a.bkp.msg = a.D.M("bkp_fail", err.Error())
	}
	a.bkp.list = list
}

// chooseBackup age sobre o item: 0 cria; os outros restauram, com confirmação.
func (a *App) chooseBackup(i int) {
	p := &a.bkp
	p.cursor = i
	if i == 0 {
		p.confirm = 0
		created, err := a.Backups.Create()
		switch {
		case err != nil:
			p.msg = a.D.M("bkp_fail", err.Error())
		case created:
			p.msg = a.D.M("bkp_created")
		default:
			p.msg = a.D.M("bkp_same")
		}
		a.reloadBackups()
		return
	}
	if i > len(p.list) {
		return
	}
	if p.confirm != i {
		p.confirm, p.msg = i, a.D.M("bkp_confirm")
		return
	}
	p.confirm = 0
	if err := a.Backups.Restore(p.list[i-1].ID); err != nil {
		p.msg = a.D.M("bkp_fail", err.Error())
	} else {
		p.msg = a.D.M("bkp_restored")
	}
	a.reloadBackups()
	p.cursor = 0
}

func (a *App) updateBackup(k Key) {
	switch k.Kind {
	case KUp, KWheelUp:
		a.bkp.cursor = max(a.bkp.cursor-1, 0)
		a.bkp.confirm = 0
	case KDown, KTab, KWheelDown:
		a.bkp.cursor = min(a.bkp.cursor+1, len(a.bkp.list))
		a.bkp.confirm = 0
	case KEnter, KSpace:
		a.chooseBackup(a.bkp.cursor)
	}
}

// viewBackup monta a aba; top é a linha da tela onde ela começa.
func (a *App) viewBackup(top int) []string {
	p := &a.bkp
	var lines []string
	msg := p.msg
	if msg == "" && len(p.list) == 0 {
		msg = a.D.M("bkp_none")
	}
	// a mensagem quebra em linhas, para não cortar o aviso de confirmação
	line := ""
	for _, word := range strings.Fields(msg) {
		if line != "" && cells(line)+1+cells(word) > a.W-2 {
			lines = append(lines, " "+a.Th.c("33", line))
			line = ""
		}
		line = strings.TrimSpace(line + " " + word)
	}
	if line != "" {
		lines = append(lines, " "+a.Th.c("33", clip(line, a.W-2)))
	}

	rows := max(a.H-top-len(lines), 1)
	first := max(p.cursor-rows+1, 0)
	for i := first; i <= len(p.list) && i < first+rows; i++ {
		var label string
		switch {
		case i == 0:
			label = "[ " + a.D.M("bkp_create") + " ]"
		case i == p.confirm:
			label = "[ " + a.D.M("bkp_restore") + " ]"
		default:
			b := p.list[i-1]
			label = a.D.M("bkp_item", b.When.Format("02/01 15:04"), b.Files)
		}
		label = " " + clip(label, a.W-3) + " "
		a.zones = append(a.zones, zone{1, 1 + cells(label), top + len(lines), "bkp:" + strconv.Itoa(i)})
		if i == p.cursor {
			label = a.Th.c("7", label)
		}
		lines = append(lines, " "+label)
	}
	return lines
}
