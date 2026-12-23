package ui

// Levar arquivos para os dotfiles: "Guardar no dotfiles" (Status) e "Adicionar
// arquivo" (Ger.). Os dois pedem um segundo toque, com Cancelar ao lado.

// keepButtons desenha, no alto do detalhe, o que dá para fazer com o arquivo aberto.
func (a *App) keepButtons(p *page) {
	f := &a.files
	if f.note != "" {
		a.hint(p, f.note)
	}
	if f.keep == "" {
		return
	}
	label := "➕ " + a.D.M("add_do")
	if f.keep == "readd" {
		label = "➕ " + a.D.M("readd_do")
	}
	if a.confirm != "keep" {
		a.buttons(p, button{"keep:", label, "32"})
		return
	}
	a.buttons(p, button{"keep:", a.D.M("confirm_btn"), "33"}, button{"keepno:", a.D.M("cancel"), "32"})
}

// keep faz a ação do botão: o 1º toque pede confirmação.
func (a *App) keep() {
	f := &a.files
	if f.keep == "" {
		return
	}
	if a.confirm != "keep" {
		a.confirm, a.scroll, a.free = "keep", 0, true
		return
	}
	a.confirm = ""
	do, done := a.Repo.Add, "add_done"
	if f.keep == "readd" {
		do, done = a.Repo.ReAdd, "readd_done"
	}
	if err := do(f.file); err != nil {
		f.note = a.D.M("bkp_fail", err.Error())
		return
	}
	f.keep, f.note = "", a.D.M(done)
	a.lists = nil // as listas mudaram
}

// pickFiles mostra os arquivos que dá para adicionar.
func (a *App) pickFiles() {
	f := &a.files
	list, err := a.Repo.Unmanaged()
	if err != nil {
		f.err = err.Error()
		return
	}
	f.picking, f.candidates, f.cursor, a.scroll = true, list, 0, 0
}
