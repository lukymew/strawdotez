package app

import (
	"path"
	"path/filepath"
	"regexp"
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

var repoURL = regexp.MustCompile(`^https://github\.com/[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9._-]+$`)

// CloneTarget confere o endereço e diz onde o projeto ficaria ("" se não valer).
func CloneTarget(home, url string) string {
	url = strings.TrimSuffix(strings.TrimSuffix(url, "/"), ".git")
	if !repoURL.MatchString(url) {
		return ""
	}
	name := path.Base(url)
	if name == "." || name == ".." {
		return ""
	}
	return filepath.Join(home, "Projects", name)
}
