package ui

import (
	"errors"
	"strings"

	"github.com/lukymew/strawdotez/internal/app"
)

// Na aba Fonte: baixar, salvar, enviar e ver o histórico dos dotfiles no GitHub.

// gitRepo é quem sabe rodar o git da fonte (app.Repo).
type gitRepo interface {
	Git(op string) (string, error)
}

func (a *App) gitButtons(p *page) {
	if _, ok := a.Repo.(gitRepo); !ok || a.ID() != "source" {
		return
	}
	pull, log := button{"git:pull", "⇣ " + a.D.M("git_pull"), "36"}, button{"git:log", a.D.M("git_log"), "37"}
	if !a.GitSend { // quem só usa o projeto não vê botões que dariam erro
		a.buttons(p, pull, log)
		return
	}
	a.buttons(p, pull, button{"git:commit", "✔ " + a.D.M("git_commit"), "32"})
	a.buttons(p, button{"git:push", "⇡ " + a.D.M("git_push"), "33"}, log)
}

// gitOpen mostra o resultado; salvar e enviar mostram antes o que vai, com o botão.
func (a *App) gitOpen(op string) {
	repo, ok := a.Repo.(gitRepo)
	if !ok {
		return
	}
	f := &a.files
	ask := map[string]string{"commit": "changes", "push": "unsent"}[op]
	run := op
	if ask != "" {
		run = ask
	}
	text, err := repo.Git(run)
	keep, note := "", ""
	switch {
	case err != nil:
	case ask != "" && strings.TrimSpace(text) == "":
		note = a.D.M("git_none_" + op)
	case op == "commit":
		keep = "commit"
	case op == "push":
		keep, note = "push", a.D.M("git_public")
	case op == "pull":
		a.lists, f.seen, note = nil, nil, a.D.M("git_pulled")
	}
	a.showText("git "+op, text, err)
	f.file, f.keep, f.note = "", keep, note
}

// gitDo salva ou envia, depois do segundo toque.
func (a *App) gitDo(op string) {
	repo, ok := a.Repo.(gitRepo)
	if !ok {
		return
	}
	f := &a.files
	out, err := repo.Git(op)
	switch {
	case errors.Is(err, app.ErrSecret):
		f.note = a.D.M("git_secret", out)
		return
	case err != nil:
		f.note = a.D.M("bkp_fail", err.Error())
		return
	}
	done := map[string]string{"commit": "git_saved", "push": "git_sent"}[op]
	f.keep, f.note = "", a.D.M(done)
	a.lists = nil
}
