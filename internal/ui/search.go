package ui

import (
	"strings"

	"github.com/lukymew/strawdotez/internal/app"
)

// Busca por nome no Status e no Ger.: tocar na caixa (ou "/") e digitar.

// searchFrom: com menos arquivos que isto a lista cabe na tela e a busca só ocuparia lugar.
const searchFrom = 8

func (a *App) searchable() bool {
	f := &a.files
	n := len(f.list)
	if f.picking {
		n = len(f.candidates)
	}
	return f.typing || len(f.query) > 0 || n >= searchFrom
}

// found diz se o caminho passa pela busca (sem busca, todos passam).
func (p *filesPane) found(path string) bool {
	return strings.Contains(strings.ToLower(path), strings.ToLower(string(p.query)))
}

func (p *filesPane) filter(list []app.File) []app.File {
	var out []app.File
	for _, x := range list {
		if p.found(x.Path) {
			out = append(out, x)
		}
	}
	return out
}

func (a *App) searchBox(p *page) {
	f := &a.files
	if !a.searchable() {
		return
	}
	label := a.Th.label("🔎 ") + a.D.M("search_files")
	switch {
	case f.typing:
		label = a.Th.label("🔎 ") + string(f.query) + "▏"
	case len(f.query) > 0:
		label = a.Th.label("🔎 ") + string(f.query)
	}
	buttons := []button{{"search:", label, "36"}}
	if len(f.query) > 0 || f.typing {
		buttons = append(buttons, button{"unsearch:", a.D.M("search_clear"), "37"})
	}
	a.buttons(p, buttons...)
}

// startSearch passa a mandar o que for digitado para a busca.
func (a *App) startSearch() {
	a.files.typing = true
	a.restartList()
}

func (a *App) clearSearch() {
	a.files.typing, a.files.query = false, nil
	a.restartList()
}

func (a *App) restartList() {
	a.files.cursor, a.files.followed, a.scroll, a.confirm = 0, "", 0, ""
}

// typeSearch trata a tecla enquanto se digita; false deixa a tecla seguir o caminho normal.
func (a *App) typeSearch(k Key) bool {
	f := &a.files
	f.keyboard = false // uma tecla chegou: o toque volta a valer
	if !isFiles(a.ID()) || a.sub != "" || !f.typing || f.open != "" && !a.splitFiles() {
		return false
	}
	switch k.Kind {
	case KRune:
		f.query = append(f.query, k.R)
	case KSpace:
		f.query = append(f.query, ' ')
	case KBackspace:
		if len(f.query) > 0 {
			f.query = f.query[:len(f.query)-1]
		}
	case KCtrlU:
		f.query = nil
	case KEnter: // termina de digitar; o filtro fica
		f.typing = false
	case KEsc:
		a.clearSearch()
		return true
	default:
		return false
	}
	a.restartList()
	return true
}
