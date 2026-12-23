package app

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Levar um arquivo do aparelho para a fonte do chezmoi. Nada é enviado ao GitHub:
// a mudança fica na cópia dos dotfiles deste aparelho.

// maxAddSize: arquivo maior que isto não entra na lista de candidatos.
const maxAddSize = 64 * 1024

// secretNames: trechos de nome que costumam guardar senha, chave ou histórico.
var secretNames = []string{"history", "_hsts", "token", "secret", "passw", "cred", "netrc",
	"cookie", "auth", "key", ".env", "ssh", "gnupg", "gitconfig-local", "local.sh",
	"viminfo", "zcompdump", "hosts.yml", "rclone", "npmrc", "pypirc", "kube", "aws"}

func looksSecret(name string) bool {
	name = strings.ToLower(name)
	return slices.ContainsFunc(secretNames, func(s string) bool { return strings.Contains(name, s) })
}

// Unmanaged são os arquivos de configuração que ainda não estão nos dotfiles: os
// ocultos da HOME e os de ~/.config, só texto pequeno e sem cara de segredo.
func (r *Repo) Unmanaged() ([]File, error) {
	managed, err := r.Managed()
	if err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for _, f := range managed {
		known[f.Path] = true
	}
	var out []File
	add := func(rel string) {
		if known[rel] || looksSecret(rel) {
			return
		}
		p := filepath.Join(r.Home, rel)
		fi, err := os.Lstat(p)
		if err != nil || !fi.Mode().IsRegular() || fi.Size() > maxAddSize {
			return
		}
		if data, err := os.ReadFile(p); err == nil && !bytes.Contains(data, []byte{0}) {
			out = append(out, File{Path: rel})
		}
	}
	top, err := os.ReadDir(r.Home)
	if err != nil {
		return nil, err
	}
	for _, e := range top {
		if strings.HasPrefix(e.Name(), ".") {
			add(e.Name())
		}
	}
	dirs, _ := os.ReadDir(filepath.Join(r.Home, ".config"))
	for _, d := range dirs {
		if !d.IsDir() {
			add(filepath.Join(".config", d.Name()))
			continue
		}
		inside, _ := os.ReadDir(filepath.Join(r.Home, ".config", d.Name()))
		for _, e := range inside {
			add(filepath.Join(".config", d.Name(), e.Name()))
		}
	}
	return out, nil
}

// Current é o arquivo como está no aparelho.
func (r *Repo) Current(path string) (string, error) {
	b, err := os.ReadFile(filepath.Join(r.Home, path))
	return string(b), err
}

// CanReAdd diz se a mudança do aparelho pode voltar para a fonte. Modelo (.tmpl) o
// chezmoi não reescreve, e arquivo apagado não tem o que guardar.
func (r *Repo) CanReAdd(path string) bool {
	p := filepath.Join(r.Home, path)
	if fi, err := os.Lstat(p); err != nil || fi.Mode()&fs.ModeType != 0 {
		return false
	}
	src, err := r.Output("source-path", p)
	src = strings.TrimSpace(src)
	return err == nil && src != "" && !strings.HasSuffix(src, ".tmpl")
}

// ReAdd guarda na fonte a versão do aparelho de um arquivo gerenciado.
func (r *Repo) ReAdd(path string) error {
	_, err := r.Output("re-add", filepath.Join(r.Home, path))
	return err
}

// Add começa a gerenciar um arquivo. O chezmoi recusa se achar um segredo nele.
func (r *Repo) Add(path string) error {
	_, err := r.Output("add", "--secrets=error", filepath.Join(r.Home, path))
	return err
}
