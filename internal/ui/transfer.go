package ui

import (
	"errors"

	"github.com/lukymew/strawdotez/internal/app"
)

// Exportar e Importar, no fim da aba Backup: levar uma cópia para outro aparelho.

// last é o último item do destaque: Exportar e Importar vêm depois das cópias.
func (p *backupPane) last() int { return 3*len(p.list) + 2 }

func (a *App) transferRow(p *page, focused string) {
	w := a.W - 2
	half := w / 2
	i := a.bkp.last() - 1
	p.add(a.configRow([]cfgCell{
		a.backupButton(i, "⬆ "+a.D.M("bkp_export"), "36"),
		a.backupButton(i+1, "⬇ "+a.D.M("bkp_import"), "36"),
	}, []int{half, w - half}, focused, ""))
}

// chooseTransfer exporta a cópia mais recente ou importa o arquivo exportado.
// Exportar pede um segundo toque: o arquivo vai para uma pasta que outros apps leem.
func (a *App) chooseTransfer(i, before int) {
	p := &a.bkp
	if i == p.last() { // Importar só acrescenta à lista
		p.confirm = 0
		from, skipped, err := a.Backups.Import()
		switch {
		case errors.Is(err, app.ErrNoExport):
			p.msg = a.D.M("bkp_import_none")
		case errors.Is(err, app.ErrImported):
			p.msg = a.D.M("bkp_imported_already")
		case err != nil:
			p.msg = a.D.M("bkp_fail", err.Error())
		default:
			p.closeFiles()
			p.msg = a.D.M("bkp_imported", from)
			if skipped > 0 {
				p.msg += " " + a.D.M("bkp_import_skipped", skipped)
			}
			a.reloadBackups()
			p.cursor = 1 // o Restaurar da cópia que chegou
		}
		return
	}
	if len(p.list) == 0 {
		p.confirm, p.msg = 0, a.D.M("bkp_none")
		return
	}
	if p.confirm != i {
		if p.confirm == 0 {
			p.before = before
		}
		p.confirm, p.msg = i, a.D.M("bkp_export_confirm")
		return
	}
	p.confirm = 0
	to, err := a.Backups.Export(p.list[0].ID)
	switch {
	case errors.Is(err, app.ErrExportPartial):
		p.msg = a.D.M("bkp_export_partial", to)
	case errors.Is(err, app.ErrExportTooBig):
		p.msg = a.D.M("bkp_export_too_big")
	case err != nil:
		p.msg = a.D.M("bkp_fail", err.Error())
	default:
		p.msg = a.D.M("bkp_exported", to)
	}
}
