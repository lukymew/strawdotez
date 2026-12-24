package app

import (
	"errors"
	"io/fs"
	"os"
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
	GitRun func(args ...string) (string, error) // nil = o git de verdade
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

func (r *Repo) sourceDir() (string, error) {
	s, err := r.Output("source-path")
	return strings.TrimSpace(s), err
}

// Source são os arquivos da fonte, sem a pasta .git.
func (r *Repo) Source() ([]File, error) {
	dir, err := r.sourceDir()
	if err != nil {
		return nil, err
	}
	var out []File
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == ".git" {
			return filepath.SkipDir
		}
		if !d.IsDir() {
			rel, _ := filepath.Rel(dir, p)
			out = append(out, File{Path: rel})
		}
		return nil
	})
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

// SourceContent lê um arquivo da fonte.
func (r *Repo) SourceContent(path string) (string, error) {
	dir, err := r.sourceDir()
	if err != nil {
		return "", err
	}
	b, err := os.ReadFile(filepath.Join(dir, path))
	return string(b), err
}
