package ui

import (
	"testing"

	"github.com/lukymew/strawdotez/internal/app"
)

type countRepo struct {
	Repo
	n *int
}

func (r countRepo) Status() ([]app.File, error) {
	*r.n++
	return []app.File{{Path: ".bashrc", Note: "M"}}, nil
}

func TestStatusAdiantado(t *testing.T) {
	n := 0
	a := newApp(48, 40)
	a.Repo = countRepo{n: &n}
	a.prefetchStatus()
	a.show(tabIndex("status"))
	if n != 1 || len(a.files.list) != 1 {
		t.Fatalf("devia usar a consulta adiantada: %d consultas, %d arquivos", n, len(a.files.list))
	}
	a.show(tabIndex("status")) // tocar de novo relê
	if n != 2 {
		t.Fatalf("devia consultar de novo: %d", n)
	}
}

func TestBotoesAvancadosRespondem(t *testing.T) {
	a := newApp(48, 40)
	a.Config = &fakeCfg{}
	a.SetStats = func(bool) error { return nil }
	a.SetPrefetch = func(bool) error { return nil }
	a.show(tabIndex("config"))
	a.configTap("stats")
	a.configTap("prefetch")
	if !a.Stats || !a.Prefetch {
		t.Fatalf("os botões deviam ligar: indicadores=%v carregar=%v", a.Stats, a.Prefetch)
	}
}
