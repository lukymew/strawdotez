package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/lukymew/strawdotez/internal/app"
)

type fakeBkp struct {
	exported string
	list     []app.Backup
	restored string
	removed  string
}

func (f *fakeBkp) List() ([]app.Backup, error) { return f.list, nil }
func (f *fakeBkp) Create() (bool, error) {
	f.list = append(f.list, app.Backup{ID: "x", When: time.Date(2026, 1, 2, 3, 4, 0, 0, time.Local), Files: 7})
	return true, nil
}
func (f *fakeBkp) Restore(id string) error { f.restored = id; return nil }

func (f *fakeBkp) Remove(id string) error {
	f.removed, f.list = id, nil
	return nil
}

func TestAbaBackup(t *testing.T) {
	for _, size := range [][2]int{{60, 40}, {110, 30}} {
		f := &fakeBkp{}
		a := newApp(size[0], size[1])
		a.Backups = f
		for k, v := range map[string]string{"tab_backup": "Backup", "bkp_create": "Criar", "bkp_do_restore": "Restaurar",
			"bkp_delete": "Limpar", "bkp_sure": "Confirmar"} {
			a.D.Msg[k] = v
		}
		tapOn(t, a, "Backup")
		tapOn(t, a, "Criar")
		tapOn(t, a, "Restaurar")
		if f.restored != "" {
			t.Fatal("um toque só não restaura")
		}
		tapOn(t, a, "Confirmar")
		if f.restored != "x" {
			t.Fatalf("%v: não restaurou", size)
		}
		tapOn(t, a, "Limpar")
		if f.removed != "" {
			t.Fatal("um toque só não apaga")
		}
		tapOn(t, a, "Confirmar")
		if f.removed != "x" {
			t.Fatalf("%v: não apagou:\n%s", size, a.View())
		}
	}
}

// Deslizar o dedo passa pelos botões; o Enter pede a confirmação.
func TestBackupDedo(t *testing.T) {
	f := &fakeBkp{}
	f.Create()
	a := newApp(60, 40)
	a.Backups = f
	a.show(tabIndex("backup"))
	a.View()
	a.Update(Key{Kind: KWheelDown})
	a.Update(Key{Kind: KEnter})
	if a.bkp.confirm != 1 || f.restored != "" {
		t.Fatal("deveria pedir confirmação:", a.bkp.confirm)
	}
}

func (f *fakeBkp) Contents(string) ([]app.BackupFile, error) {
	return []app.BackupFile{{Name: ".bashrc", Size: 2100, Lines: 58}, {Name: ".zshrc", Size: 90, Lines: 3}}, nil
}

func TestVerArquivosDoBackup(t *testing.T) {
	a := newApp(48, 40)
	a.Backups = &fakeBkp{}
	a.show(tabIndex("backup"))
	a.View()
	a.chooseBackup(0)
	if strings.Contains(a.View(), ".zshrc") {
		t.Fatal("a lista começa fechada")
	}
	a.chooseBackup(3)
	if v := a.View(); !strings.Contains(v, ".zshrc") || !strings.Contains(v, "2.1 KB") || !strings.Contains(v, "90 B") {
		t.Fatal("devia listar os arquivos com o tamanho")
	}
	a.chooseBackup(3)
	if strings.Contains(a.View(), ".zshrc") {
		t.Fatal("o segundo toque fecha")
	}
}

func (*fakeBkp) Read(string, string) ([]app.DiffRow, []string, error) {
	return []app.DiffRow{{OldN: 1, NewN: 1, Old: "velho", New: "novo"}}, []string{"velho", "igual"}, nil
}

// Esperando o 2º toque, o botão vizinho cancela em vez de agir.
func TestCancelarRestauracao(t *testing.T) {
	f := &fakeBkp{list: []app.Backup{{ID: "1"}}}
	a := newApp(46, 40)
	a.Backups = f
	a.reloadBackups()
	for _, pair := range [][2]int{{1, 2}, {2, 1}} {
		a.chooseBackup(pair[0])
		a.chooseBackup(pair[1])
		if a.bkp.confirm != 0 || a.bkp.msg != "" || f.restored != "" {
			t.Fatalf("o vizinho deveria só cancelar: %+v", a.bkp)
		}
	}
}

// Esperando confirmação, a linha de dica cancela, em qualquer tela.
func TestDicaCancela(t *testing.T) {
	f := &fakeBkp{list: []app.Backup{{ID: "1"}}}
	a := newApp(46, 40)
	a.Backups = f
	a.D.Msg["cancel"] = "Cancelar"
	a.activate("more")
	a.confirm = "update"
	tapOn(t, a, "[ Cancelar ]")
	if a.confirm != "" {
		t.Fatal("Mais: deveria cancelar")
	}
	a.show(0)
	a.confirm = "apply"
	tapOn(t, a, "[ Cancelar ]")
	if a.confirm != "" {
		t.Fatal("Início: deveria cancelar")
	}
}

func TestApresentacao(t *testing.T) {
	a := newApp(46, 30)
	seen := 0
	a.TourDone = func() error { seen++; return nil }
	a.D.Msg["tour_next"], a.D.Msg["tour_skip"], a.D.Msg["tour_start"] = "Próximo", "Pular", "Começar"
	a.openTour()
	tapOn(t, a, "Próximo")
	tapOn(t, a, "Próximo")
	tapOn(t, a, "Começar")
	if a.tourStep != 0 || seen != 1 {
		t.Fatal("termina na 3ª tela", a.tourStep, seen)
	}
	a.openTour()
	tapOn(t, a, "Pular")
	if a.tourStep != 0 || seen != 2 {
		t.Fatal("pular fecha e grava")
	}
}

func TestCancelarDevolveODestaque(t *testing.T) {
	a := newApp(46, 40)
	a.Backups = &fakeBkp{list: []app.Backup{{ID: "1"}}}
	a.activate("backup")
	for _, cancel := range []func(){func() { a.chooseBackup(2) }, a.cancelPending} {
		a.bkp.cursor = 0
		a.chooseBackup(1)
		cancel()
		if a.bkp.confirm != 0 || a.bkp.cursor != 0 {
			t.Fatal("o destaque deveria voltar", a.bkp.confirm, a.bkp.cursor)
		}
	}
}

type treeBkp struct{ fakeBkp }

func (*treeBkp) Contents(string) ([]app.BackupFile, error) {
	return []app.BackupFile{{Name: ".config/fish/config.fish", State: app.Changed, Lines: 2},
		{Name: ".config/nvim/init.lua", Lines: 2}, {Name: ".bashrc", Lines: 2}}, nil
}

func TestPastasEPrevia(t *testing.T) {
	for _, w := range []int{46, 110} {
		a := newApp(w, 40)
		a.Backups = &treeBkp{fakeBkp{list: []app.Backup{{ID: "1"}}}}
		a.D.Msg["bkp_lines"], a.D.Msg["bkp_folder_changed"] = "%d linhas", "%d mudaram"
		a.D.Msg["bkp_lines_changed"], a.D.Msg["bkp_changed_n"] = "mudaram: %d", "diferentes: %d"
		a.activate("backup")
		a.chooseBackup(3)
		v := a.View()
		if !strings.Contains(v, "config.fish") || strings.Contains(v, "init.lua") {
			t.Fatalf("%d: só a pasta com mudança abre:\n%s", w, v)
		}
		tapOn(t, a, "+ .config/nvim/")
		tapOn(t, a, "init.lua")
		if a.bkp.open != ".config/nvim/init.lua" || a.bkp.file == 0 {
			t.Fatalf("%d: o toque abre e destaca: %+v", w, a.bkp)
		}
		tapOn(t, a, "config.fish")
		if v := a.View(); !strings.Contains(v, "velho") || !strings.Contains(v, "novo") {
			t.Fatalf("%d: devia mostrar o antigo e o atual:\n%s", w, v)
		}
		if w >= splitWidth && strings.Count(a.View(), "No backup") > 1 {
			t.Fatal("na tela larga o conteúdo fica só na prévia")
		}
		for i, l := range strings.Split(a.View(), "\n") {
			if shown(l) > w {
				t.Fatalf("%d: linha %d passou da tela: %q", w, i, l)
			}
		}
		if w >= splitWidth { // o dedo leva o destaque e a prévia junto; sobre ela, rola
			a.Update(Key{Kind: KWheelDown, X: 5})
			if a.bkp.open != ".config/fish/config.fish" || a.bkp.file != 2 && a.bkp.file != 3 {
				t.Fatalf("destaque: %d %q", a.bkp.file, a.bkp.open)
			}
			file := a.bkp.file
			a.Update(Key{Kind: KWheelDown, X: 80})
			if a.bkp.file != file {
				t.Fatal("sobre a prévia o dedo não muda o destaque")
			}
		}
	}
}

func (f *fakeBkp) Export(id string) (string, error) {
	f.exported = id
	return "~/storage/downloads/x.tar.gz", nil
}
func (f *fakeBkp) Import() (string, int, error) { return "", 0, app.ErrNoExport }
func (*treeBkp) Export(string) (string, error)  { return "", nil }
func (*treeBkp) Import() (string, int, error)   { return "", 0, nil }

// Exportar pede o segundo toque; Importar, sem arquivo, explica.
func TestExportarPedeConfirmacao(t *testing.T) {
	f := &fakeBkp{}
	f.Create()
	a := newApp(46, 60)
	a.Backups = f
	a.show(tabIndex("backup"))
	a.View()
	export := a.bkp.last() - 1
	a.chooseBackup(export)
	if f.exported != "" {
		t.Fatal("o 1º toque só pergunta")
	}
	a.chooseBackup(export)
	if f.exported == "" || !strings.Contains(a.bkp.msg, "x.tar.gz") && a.bkp.msg != "bkp_exported" {
		t.Fatal(f.exported, a.bkp.msg)
	}
	a.chooseBackup(a.bkp.last())
	if !strings.Contains(a.bkp.msg, "bkp_import_none") && a.bkp.msg == "" {
		t.Fatal(a.bkp.msg)
	}
	for range 20 {
		a.Update(Key{Kind: KDown})
	}
	if a.bkp.cursor != a.bkp.last() {
		t.Fatal("o destaque vai até Importar e para", a.bkp.cursor)
	}
}

type skipBkp struct{ fakeBkp }

func (*skipBkp) Import() (string, int, error) { return "~/x.tar.gz", 3, nil }

// O menu avisa quantos arquivos do importado ficaram de fora.
func TestImportarAvisaIgnorados(t *testing.T) {
	a := newApp(46, 60)
	a.Backups = &skipBkp{}
	a.show(tabIndex("backup"))
	a.View()
	a.chooseTransfer(a.bkp.last(), 0)
	if !strings.Contains(a.bkp.msg, a.D.M("bkp_import_skipped", 3)) {
		t.Fatal(a.bkp.msg)
	}
}
