package ui

import (
	"slices"
	"strings"

	"github.com/lukymew/strawdotez/internal/app"
)

// O que cada toque nas listas de arquivos faz, e a leitura do arquivo tocado.

func (a *App) filesTap(id string) Action {
	f := &a.files
	kind, arg, _ := strings.Cut(id, ":")
	confirm := a.confirm
	if kind != "syncapply" {
		a.confirm = ""
	}
	if a.splitFiles() { // o toque não move a lista, e o destaque vai para o que foi tocado
		a.free = true
		for i, r := range a.fileRows() {
			if r.id == id {
				f.cursor = i
			}
		}
	}
	switch kind {
	case "over", "skip", "overall", "askno":
		return a.answer(kind)
	}
	if len(f.ask) > 0 { // tocar em outra coisa desiste da pergunta
		a.closeAsk()
	}
	switch kind {
	case "search":
		a.startSearch()
		f.keyboard = true
	case "unsearch":
		a.clearSearch()
	case "dir":
		f.folder, f.cursor, a.scroll = arg, 0, 0
	case "file", "new":
		if !a.splitFiles() {
			f.typing = false
		}
		a.openRow(kind, arg)
		f.followed = id
	case "pick":
		a.pickFiles()
		f.followed = ""
	case "keep":
		a.confirm = confirm
		a.keep()
	case "keepno":
		if a.splitFiles() {
			f.peek = 0
		} else {
			a.scroll = 0
		}
	case "mark":
		f.marked[arg] = !f.marked[arg]
		f.cursor = slices.IndexFunc(f.list, func(x app.File) bool { return x.Path == arg })
		a.confirm, a.free = "", true
	case "syncdiff":
		var all []string
		for _, m := range a.marked() {
			d, err := a.Repo.Diff(m)
			if err != nil {
				d = err.Error()
			}
			all = append(all, d)
		}
		if len(all) > 0 {
			text := strings.Join(all, "\n")
			if strings.TrimSpace(text) == "" {
				text = a.D.M("verify_ok")
			}
			a.showText(a.D.M("preview_title"), text, nil)
		}
	case "syncapply":
		files := a.marked()
		switch {
		case len(files) == 0:
		case a.confirm != "syncapply":
			a.confirm = "syncapply"
		default:
			a.confirm = ""
			return a.applyMarked(files)
		}
	}
	return ActNone
}

// openRow abre um arquivo da lista: o gerenciado ou um que dá para adicionar.
func (a *App) openRow(kind, arg string) {
	f := &a.files
	text, readd, err := a.read1(kind, arg)
	a.showText(arg, text, err)
	f.file, f.keep, f.note = arg, "", ""
	switch {
	case kind == "new":
		f.keep = "add"
	case a.ID() == "status" && err == nil:
		if readd {
			f.keep = "readd"
		} else {
			f.note = a.D.M("readd_no")
		}
	}
}

// seen é um arquivo já lido: o texto e se dá para guardá-lo nos dotfiles.
type seen struct {
	text  string
	readd bool
}

// read1 lê um arquivo uma vez só enquanto a aba está aberta; passar de novo por ele
// não chama o chezmoi. Erro não é guardado.
func (a *App) read1(kind, arg string) (string, bool, error) {
	key := kind + ":" + arg
	if s, ok := a.files.seen[key]; ok {
		return s.text, s.readd, nil
	}
	var s seen
	var err error
	switch {
	case kind == "new":
		s.text, err = a.Repo.Current(arg)
	case a.ID() == "status":
		if s.text, err = a.Repo.Diff(arg); err == nil {
			s.readd = a.Repo.CanReAdd(arg)
		}
	default:
		s.text, err = a.Repo.Content(arg)
	}
	if err == nil {
		if a.files.seen == nil {
			a.files.seen = map[string]seen{}
		}
		a.files.seen[key] = s
	}
	return s.text, s.readd, err
}
