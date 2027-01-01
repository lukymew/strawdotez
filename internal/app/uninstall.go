package app

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// BackupDir é a cópia feita antes de desinstalar: fica fora da pasta do programa.
const BackupDir = "straw-backup"

// programFiles é o que a desinstalação apaga (relativo ao Home). Só o programa: os
// dotfiles, os logos, o tema, a fonte e os backups antigos ficam.
var programFiles = []string{
	".local/bin/straw",
	".local/bin/straw-ui",
	".local/share/strawdotez/bin/straw",
	".local/share/strawdotez/messages.sh",
	".local/share/strawdotez/straw.json",
	".local/share/strawdotez/addons.tsv",
	".local/share/strawdotez/fonts.tsv",
	".local/share/strawdotez/modules.tsv",
	".local/share/strawdotez/profiles.tsv",
	".local/share/strawdotez/themes.tsv",
	".local/share/strawdotez/theme-colors.tsv",
	".local/share/strawdotez/scripts/backup-config.sh",
	".local/share/strawdotez/scripts/cleanup.sh",
	".local/share/strawdotez/scripts/ports.sh",
	".local/share/strawdotez/scripts/sysinfo.sh",
}

// Uninstaller remove o programa, mantendo as configurações.
type Uninstaller struct {
	Home    string
	Backups *Backups
}

// NewUninstaller guarda a cópia em ~/straw-backup.
func NewUninstaller(home string) *Uninstaller {
	b := NewBackups(home)
	b.Dir = filepath.Join(home, BackupDir)
	return &Uninstaller{Home: home, Backups: b}
}

// Backup copia os dotfiles e devolve o caminho do arquivo.
func (u *Uninstaller) Backup() (string, error) {
	if _, err := u.Backups.Create(); err != nil {
		return "", err
	}
	list, err := u.Backups.List()
	if err != nil {
		return "", err
	}
	if len(list) == 0 {
		return "", errors.New("a cópia não foi criada")
	}
	return filepath.Join(u.Backups.Dir, list[0].ID+suffix), nil
}

// Remove apaga os arquivos do programa e as pastas que ficarem vazias.
func (u *Uninstaller) Remove() error {
	// a marca vem antes: sem ela o próximo apply traria o programa de volta
	mark := filepath.Join(u.Home, uninstalledMark)
	if err := os.MkdirAll(filepath.Dir(mark), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(mark, nil, 0o644); err != nil {
		return err
	}
	var failed []error
	for _, f := range programFiles {
		if err := os.Remove(filepath.Join(u.Home, f)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			failed = append(failed, err)
		}
	}
	for _, d := range []string{"bin", "scripts"} { // só some se estiver vazia
		os.Remove(filepath.Join(u.Home, ".local", "share", "strawdotez", d))
	}
	return errors.Join(failed...)
}
