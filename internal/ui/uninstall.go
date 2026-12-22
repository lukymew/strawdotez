package ui

import "strconv"

// ActUninstall: remover o programa e sair do menu.
const ActUninstall Action = 103

// confirmations é quantas vezes é preciso confirmar, cada uma com um aviso.
const confirmations = 3

// Uninstaller é o que a tela de desinstalar precisa (feito por app.Uninstaller).
type Uninstaller interface {
	Backup() (string, error)
	Remove() error
}

type uninstallPane struct {
	step   int // confirmações já dadas
	cursor int // 0 = cancelar, 1 = confirmar
	path   string
	err    error
}

// openUninstall faz a cópia antes de perguntar qualquer coisa.
func (a *App) openUninstall() {
	a.sub, a.scroll, a.free, a.confirm = "uninstall", 0, false, ""
	a.rm = uninstallPane{}
	a.rm.path, a.rm.err = a.Uninstall.Backup()
}

// buttons dá a ordem na tela: na segunda vez eles trocam de lugar, para toques
// seguidos no mesmo ponto não confirmarem sozinhos.
func (a *App) uninstallButtons() []int {
	switch {
	case a.rm.err != nil:
		return []int{0}
	case a.rm.step == 1:
		return []int{1, 0}
	}
	return []int{0, 1}
}

func (a *App) chooseUninstall(i int) Action {
	p := &a.rm
	if i == 0 || p.err != nil {
		a.sub, a.scroll, a.free = "", 0, false
		return ActNone
	}
	p.step++
	p.cursor = 0
	if p.step < confirmations {
		return ActNone
	}
	return ActUninstall
}

func (a *App) updateUninstall(k Key) Action {
	switch k.Kind {
	case KUp, KWheelUp:
		a.rm.cursor = 0
	case KDown, KTab, KWheelDown:
		if a.rm.err == nil {
			a.rm.cursor = 1
		}
	case KEnter, KSpace:
		return a.chooseUninstall(a.rm.cursor)
	}
	return ActNone
}

func (a *App) viewUninstall(top int) []string {
	s := &a.rm
	p := &page{}
	w := a.W - 2
	var about []string
	text := func(code, msg string) {
		for _, l := range wrap(msg, w-4) {
			about = append(about, a.Th.c(code, fill(l, w-4)))
		}
	}
	if s.err != nil {
		text("31", a.D.M("rm_nobackup", s.err.Error()))
	} else {
		text("2", a.D.M("rm_about"))
		text("32", a.D.M("rm_saved", s.path))
		text("1;33", a.D.M("rm_warn"+strconv.Itoa(min(s.step, confirmations-1)+1)))
	}
	p.add(block{lines: a.panel("🗑 "+a.D.M("more_uninstall"), about)})
	for _, i := range a.uninstallButtons() {
		label, color := a.D.M("rm_cancel"), "32"
		if i == 1 {
			label, color = a.D.M("rm_confirm", s.step+1, confirmations), "31"
		}
		p.add(a.configRow([]cfgCell{{"rm:" + strconv.Itoa(i), label, color}}, []int{w}, "rm:"+strconv.Itoa(s.cursor), ""))
	}
	return a.window(p, top)
}
