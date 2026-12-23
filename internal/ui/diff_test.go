package ui

import (
	"testing"

	"github.com/lukymew/strawdotez/internal/app"
)

func TestConteudoNaoMexeNoTerminal(t *testing.T) {
	if got := printable("a\x1b[2J\tb\r"); got != "a·[2J  b" {
		t.Fatalf("sobrou controle: %q", got)
	}
	a := &App{W: 40}
	a.bkp.files = []app.BackupFile{{Name: "x", State: app.Changed}, {Name: "y"}}
	if got := a.changedFiles(); len(got) != 1 || got[0] != "x" {
		t.Fatalf("só os mudados abrem: %v", got)
	}
}

func TestTecladoPassaPelosArquivosMudados(t *testing.T) {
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
