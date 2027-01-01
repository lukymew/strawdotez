package app

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestExportarSoParaOUsuario(t *testing.T) {
	b, _, _ := setup(t)
	downloads := filepath.Join(b.Home, "storage", "downloads")
	os.MkdirAll(downloads, 0o755)
	os.MkdirAll(filepath.Join(b.Home, BackupDir), 0o755) // pasta já existente e aberta
	if _, err := b.Create(); err != nil {
		t.Fatal(err)
	}
	list, _ := b.List()
	to, err := b.Export(list[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(b.Home, BackupDir, filepath.Base(to))
	for p, want := range map[string]os.FileMode{filepath.Dir(file): 0o700, file: 0o600} {
		if fi, err := os.Stat(p); err != nil || fi.Mode().Perm() != want {
			t.Fatal(p, want, fi, err)
		}
	}
	if found, _ := os.ReadDir(downloads); len(found) != 0 {
		t.Fatal("nada deve ir para Downloads:", found)
	}
}

// O arquivo vindo de outro aparelho é achado nas três pastas, mesmo com uma exportação
// daqui, mais nova, em ~/straw-backup.
func TestImportarDeOutroAparelho(t *testing.T) {
	for _, dir := range []string{BackupDir, "storage/downloads", "."} {
		b, put, get := setup(t)
		put("Scripts/meu.sh", "x")
		if _, err := b.Create(); err != nil {
			t.Fatal(err)
		}
		list, _ := b.List()
		if _, err := b.Export(list[0].ID); err != nil {
			t.Fatal(err)
		}
		if _, _, err := b.Import(); !errors.Is(err, ErrImported) {
			t.Fatal(dir, "a própria exportação não é cópia nova:", err)
		}
		other, oput, _ := setup(t)
		oput(".bashrc", "de outro aparelho")
		if _, err := other.Create(); err != nil {
			t.Fatal(err)
		}
		olist, _ := other.List()
		data, err := os.ReadFile(filepath.Join(other.Dir, olist[0].ID+suffix))
		if err != nil {
			t.Fatal(err)
		}
		// data antiga no nome: a exportação daqui é mais nova
		put(filepath.Join(dir, exportPrefix+"20200101-000000.000"+suffix), string(data))
		from, _, err := b.Import()
		if err != nil || filepath.Base(from) != exportPrefix+"20200101-000000.000"+suffix {
			t.Fatal(dir, from, err)
		}
		list, _ = b.List()
		if err := b.Restore(list[0].ID); err != nil || get(".bashrc") != "de outro aparelho" {
			t.Fatal(dir, err, get(".bashrc"))
		}
	}
}
