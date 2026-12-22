package ui

import "testing"

type fakeRm struct{ backups, removed int }

func (f *fakeRm) Backup() (string, error) { f.backups++; return "/x.tar.gz", nil }
func (f *fakeRm) Remove() error           { f.removed++; return nil }

func TestDesinstalarPedeTresVezes(t *testing.T) {
	for _, size := range [][2]int{{45, 30}, {110, 30}} {
		f := &fakeRm{}
		a := newApp(size[0], size[1])
		a.Uninstall = f
		a.D.Msg["rm_confirm"], a.D.Msg["rm_cancel"] = "Apagar %d/%d", "Cancelar"
		a.activate("more")
		a.activate("uninstall")
		if f.backups != 1 {
			t.Fatal("o backup vem antes de tudo")
		}
		if a.Update(Key{Kind: KEnter}) != ActNone || a.sub != "" {
			t.Fatal("Enter direto deve cancelar")
		}
		a.activate("more")
		a.activate("uninstall")
		if size[0] == 45 {
			t.Log("\n" + a.View())
		}
		if tapOn(t, a, "Apagar 1/3") != ActNone || tapOn(t, a, "Apagar 2/3") != ActNone {
			t.Fatal("cedo demais")
		}
		if tapOn(t, a, "Apagar 3/3") != ActUninstall {
			t.Fatalf("%v: a terceira confirma", size)
		}
	}
}
