package ui

import "github.com/lukymew/strawdotez/internal/app"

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
	msg := p.msg
	if msg == "" && len(p.list) == 0 {
		msg = a.D.M("bkp_none")
	}
	labels := []string{"[ " + a.D.M("bkp_create") + " ]"}
	for i, b := range p.list {
		label := a.D.M("bkp_item", b.When.Format("02/01 15:04"), b.Files)
		if i+1 == p.confirm {
			label = "[ " + a.D.M("bkp_restore") + " ]"
		}
		labels = append(labels, label)
	}
	return a.listView(top, msg, labels, p.cursor)
}
