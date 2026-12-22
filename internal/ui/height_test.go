package ui

import (
	"strings"
	"testing"
)

func TestAlturaBaixa(t *testing.T) {
	for _, w := range []int{40, 110} {
		for h := 5; h <= 20; h++ {
			a := newApp(w, h)
			for _, i := range []int{0, 4, 6} {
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
	a.show(4)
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
	if s := frame("a\nb", "", false, 10, 2); strings.Contains(s, "\x1b[2J") || strings.Contains(s, "\x1b[J") {
		t.Fatalf("não deve apagar a tela: %q", s)
	}
	if s := frame("a", "", false, 10, 3); !strings.HasSuffix(s, "\x1b[2;1H\x1b[J\x1b[H") {
		t.Fatalf("deve apagar a sobra: %q", s)
	}
}

func TestRedesenhaSoOQueMudou(t *testing.T) {
	if s := frame("a\nb\nc", "a\nb\nc", false, 10, 3); s != "" {
		t.Fatalf("nada mudou, nada deve ser escrito: %q", s)
	}
	if s := frame("a\nX\nc", "a\nb\nc", false, 10, 3); s != "\x1b[2;1HX\x1b[K\x1b[H" {
		t.Fatalf("só a linha 2: %q", s)
	}
	if s := frame("abc", "", false, 3, 1); strings.Contains(s, "\x1b[K") {
		t.Fatalf("linha cheia não pode ser limpa: %q", s)
	}
}

// Com o teclado aberto em pé, a busca e as áreas ficam no alto, sem as abas.
func TestBuscaComTeclado(t *testing.T) {
	a := newApp(60, 40)
	a.Resize(60, 40)
	a.show(4)
	a.Resize(60, 22)
	top := strings.Join(strings.Split(a.View(), "\n")[:8], "\n")
	if strings.Contains(a.View(), "Config") || !strings.Contains(top, "( ") || !strings.Contains(top, "╭") {
		t.Fatalf("com teclado:\n%s", a.View())
	}
	a.Update(Key{Kind: KRune, R: 'n'})
	if string(a.Tools.Query) != "n" {
		t.Fatal("a tecla deveria ir para a busca")
	}
	a.Resize(60, 37) // só uma fileira de botões a menos
	if a.searchMode() {
		t.Fatal("poucas linhas não são o teclado")
	}
	a.Resize(60, 40)
	if !strings.Contains(a.View(), "Config") {
		t.Fatalf("sem teclado as abas voltam:\n%s", a.View())
	}
	a.Resize(100, 22) // girou: a altura menor não conta como teclado
	if a.searchMode() {
		t.Fatal("girar não é abrir o teclado")
	}
}
