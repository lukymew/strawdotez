package ui

import (
	"strings"
	"testing"
)

func TestInicioConfirmaAntesDeMudar(t *testing.T) {
	for _, size := range [][2]int{{44, 40}, {44, 20}, {30, 10}, {110, 30}, {110, 9}} {
		for _, b := range []struct{ label, id string }{{"Atualizar", "update"}, {"Aplicar", "apply"}, {"Desfazer", "undo"}} {
			a := newApp(size[0], size[1])
			for i, h := range homeButtons { // em tela pequena a lista rola até o cursor
				if h.id == b.id {
					a.Cursor = i
				}
			}
			if tapOn(t, a, b.label) != ActNone {
				t.Fatalf("%v %s: o 1º toque não pode executar", size, b.id)
			}
			if tapOn(t, a, "Confirmar?") != ActOpen || a.Open != b.id {
				t.Fatalf("%v %s: o 2º toque executa", size, b.id)
			}
		}
	}
}

// Todo tamanho cabe na tela e cada botão responde onde está desenhado.
func TestInicioTodosOsTamanhos(t *testing.T) {
	for w := 24; w <= 120; w += 4 {
		for h := 6; h <= 50; h++ {
			a := newApp(w, h)
			lines := strings.Split(a.View(), "\n")
			if len(lines) > h {
				t.Fatalf("%dx%d: %d linhas", w, h, len(lines))
			}
			for _, l := range lines {
				if cells(l) > w {
					t.Fatalf("%dx%d: linha larga: %q", w, h, l)
				}
			}
			for _, z := range a.zones {
				if z.y >= h || z.x1 > w {
					t.Fatalf("%dx%d: toque fora da tela: %+v", w, h, z)
				}
			}
		}
	}
}

// Com o tema do protótipo, a linha inteira é pintada sem passar da largura.
func TestFundoPintado(t *testing.T) {
	a := newApp(46, 44)
	a.Th = Theme{Color: true, Plain: true, Palette: PaletteByID("")}
	for i, l := range strings.Split(a.View(), "\n") {
		if n := cells(ansi.ReplaceAllString(l, "")); n != 46 || !strings.Contains(l, "48;2;14;20;27") {
			t.Fatalf("linha %d: %d colunas: %q", i, n, l)
		}
	}
}

type countingCfg struct {
	fakeCfg
	reads int
}

func (c *countingCfg) Get(k string) string { c.reads++; return c.fakeCfg.Get(k) }

func TestInicioLeCadaEscolhaUmaVez(t *testing.T) {
	a := newApp(46, 40)
	c := &countingCfg{fakeCfg: fakeCfg{"bash"}}
	a.Config = c
	for range 5 {
		a.View()
	}
	if c.reads != 2 { // shell e perfil
		t.Fatal("leituras:", c.reads)
	}
	a.show(0)
	a.View()
	if c.reads != 4 {
		t.Fatal("voltar ao Início relê:", c.reads)
	}
}

// As três linhas de botões terminam na mesma coluna, em qualquer largura.
func TestBotoesAlinhados(t *testing.T) {
	for w := 40; w <= 89; w++ {
		a := newApp(w, 40)
		ends := map[int]bool{}
		for _, l := range a.cards(0, 0, w) {
			ends[cells(l)] = true
		}
		if len(ends) != 1 {
			t.Fatalf("largura %d: %v", w, ends)
		}
	}
}
