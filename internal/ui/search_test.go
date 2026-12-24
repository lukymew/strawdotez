package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/lukymew/strawdotez/internal/app"
)

type bigRepo struct{ fakeRepo }

func (bigRepo) Managed() ([]app.File, error) {
	var out []app.File
	for i := range 12 {
		out = append(out, app.File{Path: fmt.Sprintf(".config/app%02d/conf", i)})
	}
	return append(out, app.File{Path: ".zshrc"}), nil
}

func typeQuery(a *App, s string) {
	for _, r := range s {
		a.Update(Key{Kind: KRune, R: r})
	}
}

// Buscar acha arquivos dentro das pastas; "q" é letra, não sair; Esc limpa.
func TestBuscaNosArquivos(t *testing.T) {
	for _, w := range []int{46, 100} {
		a := newApp(w, 40)
		a.Repo = bigRepo{}
		a.show(tabIndex("managed"))
		if !strings.Contains(a.View(), "search_files") {
			t.Fatal("lista longa mostra a busca")
		}
		a.Update(Key{Kind: KRune, R: '/'})
		typeQuery(a, "ZSH")
		a.View()
		if rows := a.fileRows(); len(rows) != 1 || rows[0].id != "file:.zshrc" {
			t.Fatal(rows)
		}
		if act := a.Update(Key{Kind: KRune, R: 'q'}); act != ActNone || len(a.fileRows()) != 0 {
			t.Fatal("q entra na busca")
		}
		a.Update(Key{Kind: KBackspace})
		a.Update(Key{Kind: KEnter})
		if a.files.typing || len(a.fileRows()) != 1 {
			t.Fatal("Enter termina e mantém o filtro")
		}
		a.Update(Key{Kind: KEsc})
		if len(a.files.query) != 0 || a.ID() != "managed" {
			t.Fatal("Esc limpa a busca sem sair da aba", a.ID())
		}
	}
}

func TestListaCurtaSemBusca(t *testing.T) {
	a := newApp(46, 40)
	a.Repo = fakeRepo{}
	a.show(tabIndex("status"))
	if strings.Contains(a.View(), "search_files") {
		t.Fatal("poucos arquivos: sem busca")
	}
}

// Tocar na caixa começa a busca e pausa o toque para o teclado abrir.
func TestToqueNaBusca(t *testing.T) {
	a := newApp(46, 40)
	a.Repo = bigRepo{}
	a.show(tabIndex("managed"))
	a.View()
	a.tap("search:")
	if !a.files.typing || !a.files.keyboard {
		t.Fatal("devia digitar e abrir o teclado")
	}
	typeQuery(a, "app03")
	if a.files.keyboard || len(a.fileRows()) != 1 {
		t.Fatal(a.fileRows())
	}
	a.tap("unsearch:")
	if a.files.typing || len(a.fileRows()) < 2 {
		t.Fatal("Limpar volta à lista")
	}
}
