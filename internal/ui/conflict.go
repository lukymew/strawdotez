package ui

import (
	"slices"
	"strings"

	"github.com/lukymew/strawdotez/internal/app"
)

// Aplicar sem sair do menu. Quando um arquivo marcado foi mudado no aparelho, o
// chezmoi perguntaria no terminal; aqui a pergunta vem antes, com a diferença na caixa.

// applyMarked separa o que dá para aplicar direto do que precisa de resposta. O status
// é lido de novo: o arquivo pode ter mudado depois que a lista abriu.
func (a *App) applyMarked(files []string) Action {
	now, err := a.Repo.Status()
	if err != nil { // sem saber o que mudou, o chezmoi pergunta no terminal
		a.Run = app.Choice{Files: files}
		return ActRun
	}
	f := &a.files
	f.ask, f.take = nil, nil
	for _, path := range files {
		if slices.ContainsFunc(now, func(x app.File) bool { return x.Path == path && x.Conflict }) {
			f.ask = append(f.ask, path)
		} else {
			f.take = append(f.take, path)
		}
	}
	return a.askNext()
}

// applyAll é o Aplicar do Início: o mesmo caminho, com tudo o que está diferente. Se
// houver script para rodar (ou nada na lista), segue pelo terminal, como antes.
func (a *App) applyAll() Action {
	if a.Repo == nil || a.Quiet == nil {
		return a.activate("apply")
	}
	now, err := a.Repo.Status()
	if err != nil || len(now) == 0 || slices.ContainsFunc(now, func(x app.File) bool { return strings.Contains(x.Note, "R") }) {
		return a.activate("apply")
	}
	var files []string
	for _, x := range now {
		files = append(files, x.Path)
	}
	a.activate("status")
	return a.applyMarked(files)
}

// askNext mostra a próxima pergunta ou, sem mais perguntas, aplica.
func (a *App) askNext() Action {
	f := &a.files
	if len(f.ask) > 0 {
		path := f.ask[0]
		text, err := a.Repo.Diff(path)
		a.showText(path, text, err)
		f.file, f.keep, f.note = path, "", a.D.M("ask_conflict", "~/"+path)
		f.peek, a.scroll, a.free = 0, 0, true
		return ActNone
	}
	files := f.take
	a.closeAsk()
	if len(files) == 0 {
		a.flash = a.D.M("applied_none")
		return ActNone
	}
	c := app.Choice{Files: files, Quiet: true}
	a.Run = c
	if a.Quiet == nil || a.Quiet(c) != nil {
		return ActRun // deu erro: o terminal mostra o porquê
	}
	a.lists = nil
	a.loadFiles()
	a.flash = a.D.M("applied")
	return ActNone
}

// closeAsk desiste da pergunta e volta para a lista.
func (a *App) closeAsk() {
	f := &a.files
	f.ask, f.take, f.open, f.text, f.note, f.followed = nil, nil, "", nil, "", ""
	a.scroll, a.free = 0, false
}

// askButtons são as respostas, as mesmas que o chezmoi daria.
func (a *App) askButtons(p *page) {
	a.hint(p, a.files.note)
	a.buttons(p, button{"over:", a.D.M("over"), "33"}, button{"skip:", a.D.M("skip"), "36"})
	a.buttons(p, button{"overall:", a.D.M("over_all"), "33"}, button{"askno:", a.D.M("cancel"), "32"})
}

// answer trata o toque numa das respostas.
func (a *App) answer(kind string) Action {
	f := &a.files
	if len(f.ask) == 0 {
		return ActNone
	}
	switch kind {
	case "over":
		f.take = append(f.take, f.ask[0])
		f.ask = f.ask[1:]
	case "skip":
		f.ask = f.ask[1:]
	case "overall":
		f.take = append(f.take, f.ask...)
		f.ask = nil
	default:
		a.closeAsk()
		return ActNone
	}
	return a.askNext()
}
