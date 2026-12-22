package ui

import (
	"testing"
	"time"

	"github.com/lukymew/strawdotez/internal/app"
)

type fakeBkp struct {
	list     []app.Backup
	restored string
}

func (f *fakeBkp) List() ([]app.Backup, error) { return f.list, nil }
func (f *fakeBkp) Create() (bool, error) {
	f.list = append(f.list, app.Backup{ID: "x", When: time.Date(2026, 1, 2, 3, 4, 0, 0, time.Local), Files: 7})
	return true, nil
}
func (f *fakeBkp) Restore(id string) error { f.restored = id; return nil }

func TestAbaBackup(t *testing.T) {
	for _, size := range [][2]int{{40, 24}, {110, 8}} {
		f := &fakeBkp{}
		a := newApp(size[0], size[1])
		a.Backups = f
		a.D.Msg["tab_backup"], a.D.Msg["bkp_create"] = "Backup", "Criar"
		a.D.Msg["bkp_item"], a.D.Msg["bkp_restore"] = "%s (%d)", "Confirmar"
		tapOn(t, a, "Backup")
		tapOn(t, a, "Criar")
		tapOn(t, a, "02/01 03:04")
		if f.restored != "" {
			t.Fatal("um toque só não restaura")
		}
		tapOn(t, a, "Confirmar")
		if f.restored != "x" {
			t.Fatalf("%v: não restaurou", size)
		}
	}
}
