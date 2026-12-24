package ui

// A linha de dica, logo acima do rodapé: diz o que o toque faz no que está
// selecionado. Esperando uma confirmação, ela vira o lugar de Cancelar.

// hintRows: em tela baixa a dica só aparece quando há o que cancelar.
const hintRows = 24

// pending diz se algum botão espera o 2º toque. Desinstalar e a Loja têm o
// próprio Cancelar.
func (a *App) pending() bool {
	return a.confirm != "" || a.ID() == "backup" && a.bkp.confirm > 0 || a.hasCatalog() && a.cat.confirm > 0
}

func (a *App) cancelPending() {
	if a.bkp.confirm > 0 {
		a.bkp.cancel()
	}
	a.confirm, a.cat.confirm, a.free = "", 0, true
}

// hintKey é a mensagem da dica para o que está na tela.
func (a *App) hintKey() string {
	switch {
	case a.sub == "uninstall":
		return ""
	case a.sub != "":
		return "hint_" + a.sub
	}
	switch id := a.ID(); id {
	case "backup":
		p := &a.bkp
		switch {
		case p.file > 0:
			return "hint_bkp_file"
		case p.cursor == 0:
			return "hint_bkp_create"
		case p.cursor == p.last()-1:
			return "hint_bkp_export"
		case p.cursor == p.last():
			return "hint_bkp_import"
		}
		return [...]string{"hint_bkp_restore", "hint_bkp_delete", "hint_bkp_view"}[(p.cursor-1)%3]
	case "status", "managed":
		f := &a.files
		switch {
		case f.open != "":
			return "hint_detail"
		case f.picking:
			return "hint_pick"
		case id == "managed" && f.folder == "":
			return "hint_folder"
		case id == "status":
			return "hint_status"
		}
		return "hint_file"
	default:
		return "hint_" + id
	}
}

func (a *App) hintHeight() int {
	switch {
	case !a.hasFooter():
		return 0
	case a.pending(), a.flash != "":
		return 1
	case a.H >= hintRows && a.hintKey() != "":
		return 1
	}
	return 0
}

// hintLine desenha a dica (ou o Cancelar) na linha y.
func (a *App) hintLine(y int) string {
	if !a.pending() {
		if a.flash != "" {
			return " " + a.Th.c("1;32", clip(a.flash, a.W-2))
		}
		return " " + a.Th.c("2", clip(a.D.M(a.hintKey()), a.W-2))
	}
	label := "[ " + a.D.M("cancel") + " ]"
	a.zones = append(a.zones, zone{1, 1 + cells(label), y, "cancelpending"})
	return " " + a.Th.c("1;32", label) + " " + a.Th.c("33", clip(a.D.M("hint_again"), max(a.W-cells(label)-3, 0)))
}
