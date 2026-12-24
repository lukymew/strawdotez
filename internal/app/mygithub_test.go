package app

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func fakeHub(fail string, ran *[]string) *MyGitHub {
	return &MyGitHub{Run: func(_, name string, args ...string) (string, error) {
		cmd := name + " " + strings.Join(args, " ")
		*ran = append(*ran, cmd)
		switch {
		case fail != "" && strings.HasPrefix(cmd, fail):
			return "", errors.New("falhou")
		case strings.HasPrefix(cmd, "gh repo view"), strings.HasPrefix(cmd, "git remote get-url upstream"):
			return "", errors.New("não existe")
		case cmd == "git remote get-url origin":
			return "https://github.com/lukymew/strawdotez.git", nil
		}
		return "", nil
	}}
}

func TestMeuGitHubCriaPrivado(t *testing.T) {
	var ran []string
	if err := fakeHub("", &ran).Create("ana", "meus-dotfiles"); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"gh repo create ana/meus-dotfiles --private",
		"git remote add upstream https://github.com/lukymew/strawdotez.git",
		"git remote set-url origin https://github.com/ana/meus-dotfiles.git",
		"git push -u origin HEAD",
	} {
		if !slices.Contains(ran, want) {
			t.Fatal("faltou", want, ran)
		}
	}
}

func TestMeuGitHubDesfazSeOEnvioFalha(t *testing.T) {
	var ran []string
	if fakeHub("git push", &ran).Create("ana", "x") == nil {
		t.Fatal("deveria falhar")
	}
	if !slices.Contains(ran, "git remote set-url origin https://github.com/lukymew/strawdotez.git") ||
		!slices.Contains(ran, "git remote remove upstream") {
		t.Fatal("os endereços deveriam voltar", ran)
	}
}

func TestMeuGitHubRecusa(t *testing.T) {
	var ran []string
	m := fakeHub("", &ran)
	if err := m.Create("ana", "../x y"); !errors.Is(err, ErrRepoName) {
		t.Fatal(err)
	}
	if !m.Mine("LukyMew") || m.Mine("ana") {
		t.Fatal("Mine")
	}
}
