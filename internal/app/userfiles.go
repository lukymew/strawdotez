package app

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// userDirs são as pastas de quem usa: o chezmoi não as gerencia, mas o backup leva.
var userDirs = []string{".config/strawdotez", "Scripts"}

// uninstalledMark diz ao chezmoi para não trazer o programa de volta; não é dado de ninguém.
const uninstalledMark = ".config/strawdotez/uninstalled"

// userFiles lista os arquivos dessas pastas. Se a própria pasta é um atalho, segue o
// atalho; atalhos dentro dela são guardados como atalhos.
func userFiles(home string) ([]string, error) {
	var out []string
	for _, dir := range userDirs {
		root, err := filepath.EvalSymlinks(filepath.Join(home, dir))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if fi, err := os.Stat(root); err != nil || !fi.IsDir() {
			continue
		}
		err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			rel, err := filepath.Rel(root, p)
			if err != nil {
				return err
			}
			if name := filepath.ToSlash(filepath.Join(dir, rel)); name != uninstalledMark {
				out = append(out, name)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

func isUserFile(name string) bool {
	return slices.ContainsFunc(userDirs, func(d string) bool { return strings.HasPrefix(name, d+"/") })
}
