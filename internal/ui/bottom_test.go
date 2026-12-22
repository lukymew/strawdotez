package ui

import (
	"strings"
	"testing"
)

// Quando o teclado abre, o Termux corta o topo. O que sobra tem de ser igual ao que
// o menu desenha no tamanho novo: nada se mexe.
func TestTecladoNaoMexeNaBusca(t *testing.T) {
	a := newApp(46, 40)
	a.show(1)
	antes := strings.Split(a.View(), "\n")
	a.Resize(46, 20)
	depois := strings.Split(a.View(), "\n")
	for i, l := range depois {
		if l != antes[20+i] {
			t.Fatalf("linha %d mudou: %q -> %q", i, antes[20+i], l)
		}
	}
}

func TestListaDeBaixoParaCima(t *testing.T) {
	a := newApp(46, 30)
	a.show(1)
	v := a.View()
	first, second := a.Tools.Visible()[0].Pkg, a.Tools.Visible()[1].Pkg
	if lineOf(t, v, first) <= lineOf(t, v, second) {
		t.Fatal("o primeiro item fica embaixo:\n" + v)
	}
	a.Update(Key{Kind: KUp})
	if a.Tools.Cursor != 1 {
		t.Fatal("seta para cima sobe na tela:", a.Tools.Cursor)
	}
	tapOn(t, a, first)
	if !a.Tools.Marked[first] {
		t.Fatal("o toque marca o item certo")
	}
}
