package app

import (
	"errors"
	"os"
	"regexp"
	"strings"

	"github.com/lukymew/strawdotez/internal/proc"
)

// "Guardar no meu GitHub": um repositório privado da pessoa vira o destino do Enviar
// (origin), e o do projeto continua como fonte das atualizações (upstream). Um fork de
// repositório público seria público, por isso é um repositório novo.
type MyGitHub struct {
	Source string // pasta do repositório dos dotfiles
	// Run roda um programa na pasta e devolve o que ele escreveu (nil: de verdade).
	Run func(dir, name string, args ...string) (string, error)
}

func (m *MyGitHub) run(name string, args ...string) (string, error) {
	if m.Run != nil {
		return m.Run(m.Source, name, args...)
	}
	c := proc.Command(name, args...)
	c.Dir = m.Source
	c.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GH_PROMPT_DISABLED=1")
	b, err := c.CombinedOutput()
	out := strings.TrimSpace(string(b))
	if err != nil && out != "" {
		err = errors.New(out)
	}
	return out, err
}

// ErrRepoName: nome que o GitHub não aceitaria. ErrRepoExists: já há um com ele.
var (
	ErrRepoName   = errors.New("repo name")
	ErrRepoExists = errors.New("repo exists")
)

var repoName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,99}$`)

// User é o nome de quem está logado no gh; erro se não houver login.
func (m *MyGitHub) User() (string, error) {
	return m.run("gh", "api", "user", "--jq", ".login")
}

// Mine diz se o destino atual do Enviar já é um repositório dessa pessoa.
func (m *MyGitHub) Mine(user string) bool {
	url, err := m.run("git", "remote", "get-url", "origin")
	if err != nil {
		return false
	}
	url = strings.ToLower(strings.ReplaceAll(url, "github.com:", "github.com/"))
	return strings.Contains(url, "github.com/"+strings.ToLower(user)+"/")
}

// Create faz o repositório privado, aponta origin para ele e envia. Nunca usa um que já
// existe. Se o envio falhar, os endereços voltam a ser os de antes.
func (m *MyGitHub) Create(user, name string) error {
	if !repoName.MatchString(name) {
		return ErrRepoName
	}
	full := user + "/" + name
	if _, err := m.run("gh", "repo", "view", full, "--json", "name"); err == nil {
		return ErrRepoExists
	}
	old, err := m.run("git", "remote", "get-url", "origin")
	if err != nil {
		return err
	}
	// cópia rasa não pode ser enviada para um repositório vazio
	if s, _ := m.run("git", "rev-parse", "--is-shallow-repository"); s == "true" {
		if _, err := m.run("git", "fetch", "--unshallow", "origin"); err != nil {
			return err
		}
	}
	if _, err := m.run("gh", "repo", "create", full, "--private"); err != nil {
		return err
	}
	if _, err := m.run("gh", "auth", "setup-git"); err != nil { // o git passa a usar o login do gh
		return err
	}
	_, err = m.run("git", "remote", "get-url", "upstream")
	added := err != nil
	if added { // se já existe, o upstream continua sendo o projeto
		if _, err := m.run("git", "remote", "add", "upstream", old); err != nil {
			return err
		}
	}
	if _, err := m.run("git", "remote", "set-url", "origin", "https://github.com/"+full+".git"); err != nil {
		return err
	}
	if _, err := m.run("git", "push", "-u", "origin", "HEAD"); err != nil {
		m.run("git", "remote", "set-url", "origin", old)
		if added {
			m.run("git", "remote", "remove", "upstream")
		}
		return err
	}
	return nil
}
