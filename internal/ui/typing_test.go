package ui

import (
	"strings"
	"testing"
)

// O topo da tela não pode mudar quando o teclado abre, e o que sobra embaixo fica
// em branco para o Termux descartar.
func TestTecladoNaoMexeNaTela(t *testing.T) {
	a := newApp(46, 40)
	a.show(1)
	a.Update(Key{Kind: KClick, X: 3, Y: a.top() + a.Tools.searchY()})
	antes := strings.Split(a.View(), "\n")
	for i := 40 * 45 / 100; i < len(antes); i++ {
		if strings.TrimSpace(antes[i]) != "" {
			t.Fatalf("linha %d deveria estar em branco: %q", i, antes[i])
		}
	}
	a.Resize(46, 21) // teclado aberto
	depois := strings.Split(a.View(), "\n")
	for i, l := range depois {
		if l != antes[i] {
			t.Fatalf("linha %d mudou: %q -> %q", i, antes[i], l)
		}
	}
	a.Update(Key{Kind: KRune, R: 'n'})
	a.Resize(46, 40) // teclado fechado
	if a.typing.h != 0 || a.top() == 0 {
		t.Fatal("deveria voltar ao normal")
	}
}

func TestAbaMais(t *testing.T) {
	for _, size := range [][2]int{{46, 40}, {46, 18}, {30, 14}, {110, 12}} {
		for i, it := range moreItems {
			a := newApp(size[0], size[1])
			a.show(len(appTabs) - 1)
			for range i { // em tela baixa a lista rola até o cursor
				a.Update(Key{Kind: KDown})
			}
			label := map[string]string{"doctor": "Diagnóstico", "about": "menu_about", "config-bash": "Todas", "menu": "Menu de texto"}[it.id]
			if it.id == "about" {
				label = a.D.M("menu_about")
			}
			if tapOn(t, a, label) != ActOpen || a.Open != it.id {
				t.Fatalf("%v: %s abriu %q", size, it.id, a.Open)
			}
		}
	}
}
