package ui

import "testing"

type readRepo struct {
	fakeRepo
	reads *int
}

func (c readRepo) Content(string) (string, error) { *c.reads++; return "conteudo", nil }

// Voltar a um arquivo já visto não chama o chezmoi de novo.
func TestPreviaGuardada(t *testing.T) {
	n := 0
	a := newApp(120, 34)
	a.Repo = readRepo{reads: &n}
	a.activate("managed")
	a.openRow("file", ".bashrc")
	a.openRow("file", ".bashrc")
	if n != 1 {
		t.Fatal("leu", n, "vezes")
	}
	a.show(a.Tab) // tocar de novo na aba relê
	a.openRow("file", ".bashrc")
	if n != 2 {
		t.Fatal("deveria reler:", n)
	}
}
