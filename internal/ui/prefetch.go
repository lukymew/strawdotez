package ui

import "github.com/lukymew/strawdotez/internal/app"

// Com a opção ligada, o Status é consultado em segundo plano assim que o menu abre.
// Desligada (o padrão), nada roda até a aba ser aberta.

type statusResult struct {
	list []app.File
	err  error
}

// prefetchStatus começa a consulta; a resposta fica esperando no canal.
func (a *App) prefetchStatus() {
	if a.Repo == nil {
		return
	}
	done, repo := make(chan statusResult, 1), a.Repo
	a.prefetched = done
	go func() {
		list, err := repo.Status()
		done <- statusResult{list, err}
	}()
}

// status usa a consulta adiantada, se houver (esperando terminar), ou consulta agora.
func (a *App) status() ([]app.File, error) {
	if a.prefetched == nil {
		return a.Repo.Status()
	}
	r := <-a.prefetched
	a.prefetched = nil
	return r.list, r.err
}

// dropPrefetch espera a consulta terminar e joga fora. Antes de qualquer ação: o
// resultado ficaria velho, e dois chezmoi ao mesmo tempo disputam a mesma trava.
func (a *App) dropPrefetch() {
	if a.prefetched != nil {
		<-a.prefetched
		a.prefetched = nil
	}
}
