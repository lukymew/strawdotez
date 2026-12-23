package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/lukymew/strawdotez/internal/app"
)

type fakeBkp struct {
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
	a.show(8)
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

func (*fakeBkp) Diff(string, string) ([]app.DiffRow, error) { return nil, nil }

func (*fakeBkp) Lines(string, string) ([]string, error) { return nil, nil }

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
