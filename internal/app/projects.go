package app

import (
	"path"
	"path/filepath"
	"strings"
)

// Project é um projeto do GitHub que a Loja sabe baixar.
type Project struct {
	Name  string // dono/repositório
	Owner bool   // do dono do strawdotez
}

// Projects é a lista curada.
var Projects = []Project{
	{"lukymew/strawdotez", true},
	{"tetsuya-dev-jp/chezmoi-tui", false},
	{"reekta92/clin-rs", false},
}

// validRepo aceita só "dono/nome" do GitHub, com os caracteres que o GitHub permite.
func validRepo(url string) bool {
	rest, ok := strings.CutPrefix(url, "https://github.com/")
	owner, name, slash := strings.Cut(rest, "/")
	return ok && slash && name != "" && owner != "" && owner[0] != '-' &&
		only(owner, "-") && only(name, "._-")
}

// only diz se s tem apenas letras, números e os caracteres de extra.
func only(s, extra string) bool {
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune(extra, r)) {
			return false
		}
	}
	return true
}

// CloneTarget confere o endereço e diz onde o projeto ficaria ("" se não valer).
func CloneTarget(home, url string) string {
	url = strings.TrimSuffix(strings.TrimSuffix(url, "/"), ".git")
	if !validRepo(url) {
		return ""
	}
	name := path.Base(url)
	if name == "." || name == ".." {
		return ""
	}
	return filepath.Join(home, "Projects", name)
}
