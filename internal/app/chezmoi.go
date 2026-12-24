package app

import (
	"errors"
	"path/filepath"
	"strings"

	"github.com/lukymew/strawdotez/internal/proc"
)

// File é um arquivo mostrado nas abas Status, Ger., Fonte e Sync.
type File struct {
	Path string // relativo ao Home (ou à fonte, na aba Fonte)
	Note string // código do chezmoi status
	// Conflict: mudou no aparelho e aplicar mexeria nele (o chezmoi perguntaria)
	Conflict bool
}

// Repo lê o chezmoi (quem aplica é o laço principal, com cópia antes) e roda o git da fonte.
type Repo struct {
	Home   string
	Output func(args ...string) (string, error)
}

// NewRepo liga o Repo ao chezmoi instalado.
func NewRepo(home string) *Repo {
	return &Repo{Home: home, Output: func(args ...string) (string, error) {
		c := proc.Command("chezmoi", append([]string{"--no-pager", "--color=false", "--no-tty"}, args...)...)
		var why strings.Builder
		c.Stderr = &why // o erro aparece na tela, não por cima dela
		b, err := c.Output()
		if err != nil && why.Len() > 0 {
			err = errors.New(strings.TrimSpace(why.String()))
		}
		return string(b), err
	}}
}

func lines(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimRight(l, "\r"); strings.TrimSpace(l) != "" {
			out = append(out, l)
		}
	}
	return out
}

// Status são os arquivos diferentes da fonte ("XY caminho").
func (r *Repo) Status() ([]File, error) {
	s, err := r.Output("status")
	var out []File
	for _, l := range lines(s) {
		if len(l) > 3 {
			// as duas colunas preenchidas: mudou no aparelho e aplicar mexeria nele
			out = append(out, File{Path: l[3:], Note: strings.TrimSpace(l[:2]), Conflict: l[0] != ' ' && l[1] != ' '})
		}
	}
	return out, err
}

// Managed são os arquivos gerenciados.
func (r *Repo) Managed() ([]File, error) {
	s, err := r.Output("managed", "--include=files")
	var out []File
	for _, l := range lines(s) {
		out = append(out, File{Path: l})
	}
	return out, err
}

// Diff mostra o que mudaria ao aplicar o arquivo.
func (r *Repo) Diff(path string) (string, error) {
	return r.Output("diff", filepath.Join(r.Home, path))
}

// Content é o arquivo como o chezmoi o geraria.
func (r *Repo) Content(path string) (string, error) {
	return r.Output("cat", filepath.Join(r.Home, path))
}
