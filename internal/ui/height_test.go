package ui

import (
	"strings"
	"testing"
)

func TestAlturaBaixa(t *testing.T) {
	for _, w := range []int{40, 110} {
		for h := 5; h <= 20; h++ {
			a := newApp(w, h)
			for _, i := range []int{0, 1} {
				a.show(i)
				a.Resize(w, h)
				if n := len(strings.Split(a.View(), "\n")); n > h {
					t.Errorf("w=%d h=%d aba=%s: %d linhas", w, h, a.ID(), n)
				}
			}
		}
	}
}

// Com teclado aberto deitado, o toque precisa cair no item certo.
func TestToqueCompacto(t *testing.T) {
	a := newApp(110, 8)
	a.show(1)
	a.Resize(110, 8)
	tapOn(t, a, "nmap")
	if !a.Tools.Marked["nmap"] {
		t.Fatal("toque deveria marcar nmap")
	}
	tapOn(t, a, "Voltar")
	if a.ID() != "home" {
		t.Fatal("Voltar")
	}
}

func TestRedesenhoSemTelaPreta(t *testing.T) {
	if s := frame("a\nb", "", false, 10, 2, 1); strings.Contains(s, "\x1b[2J") || strings.Contains(s, "\x1b[J") {
		t.Fatalf("não deve apagar a tela: %q", s)
	}
	if s := frame("a", "", false, 10, 3, 1); !strings.HasSuffix(s, "\x1b[2;1H\x1b[J\x1b[1;1H") {
		t.Fatalf("deve apagar a sobra: %q", s)
	}
}

func TestRedesenhaSoOQueMudou(t *testing.T) {
	if s := frame("a\nb\nc", "a\nb\nc", false, 10, 3, 1); s != "" {
		t.Fatalf("nada mudou, nada deve ser escrito: %q", s)
	}
	if s := frame("a\nX\nc", "a\nb\nc", false, 10, 3, 1); s != "\x1b[2;1HX\x1b[K\x1b[1;1H" {
		t.Fatalf("só a linha 2: %q", s)
	}
	if s := frame("abc", "", false, 3, 1, 1); strings.Contains(s, "\x1b[K") {
		t.Fatalf("linha cheia não pode ser limpa: %q", s)
	}
}
