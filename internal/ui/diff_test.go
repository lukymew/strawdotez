package ui

import (
	"testing"

	"github.com/lukymew/strawdotez/internal/app"
)

func TestConteudoNaoMexeNoTerminal(t *testing.T) {
	if got := printable("a\x1b[2J\tb\r"); got != "a·[2J  b" {
		t.Fatalf("sobrou controle: %q", got)
	}
}

func TestTecladoPassaPelosArquivos(t *testing.T) {
	a := &App{W: 40, Backups: &fakeBkp{}}
	a.bkp.list = []app.Backup{{ID: "1"}, {ID: "2"}}
	a.bkp.shown, a.bkp.cursor = "1", 3
	a.bkp.files = []app.BackupFile{{Name: "x", State: app.Changed}}
	step := func(k KeyKind, cursor, file int) {
		a.updateBackup(Key{Kind: k})
		if a.bkp.cursor != cursor || a.bkp.file != file {
			t.Fatalf("destaque em %d/%d, esperava %d/%d", a.bkp.cursor, a.bkp.file, cursor, file)
		}
	}
	step(KDown, 3, 1)
	step(KDown, 4, 0)
	step(KUp, 3, 1)
	step(KUp, 3, 0)
}

// A linha do arquivo abre; no mudado, as abas trocam entre o que mudou e o conteúdo.
func TestAbasDoArquivoMudado(t *testing.T) {
	a := newApp(46, 40)
	a.Backups = &fakeBkp{}
	a.bkp.shown, a.bkp.files = "1", []app.BackupFile{{Name: "x", State: app.Changed}}
	a.bkp.file = 1
	a.updateBackup(Key{Kind: KEnter})
	a.updateBackup(Key{Kind: KSpace})
	if a.bkp.open != "x" || !a.bkp.whole {
		t.Fatal("Enter abre e Espaço troca de aba")
	}
	a.tap("bkptab:changes")
	if a.bkp.whole {
		t.Fatal("o toque volta para Mudanças")
	}
	a.updateBackup(Key{Kind: KEnter})
	if a.bkp.open != "" {
		t.Fatal("Enter de novo fecha")
	}
}
