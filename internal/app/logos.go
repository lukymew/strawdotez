package app

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Os logos de quem usa ficam em ~/.config/strawdotez/logos, um arquivo por logo. O
// antigo "custom" (~/.config/strawdotez/logo.txt) continua valendo.

func (c *Config) userLogos() string { return filepath.Join(c.Home, ".config", "strawdotez", "logos") }

func (c *Config) customLogo() string {
	return filepath.Join(c.Home, ".config", "strawdotez", "logo.txt")
}

// logoPath é o arquivo do logo: o seu, se existir, senão o do projeto.
func (c *Config) logoPath(name string) string {
	if name == "custom" {
		return c.customLogo()
	}
	own := filepath.Join(c.userLogos(), name+".txt")
	if _, err := os.Stat(own); err == nil {
		return own
	}
	return filepath.Join(c.share(), "logos", name+".txt")
}

// logoNames são os logos do projeto, os seus e "none".
func (c *Config) logoNames() []string {
	var out []string
	seen := map[string]bool{}
	for _, dir := range []string{filepath.Join(c.share(), "logos"), c.userLogos()} {
		files, _ := filepath.Glob(filepath.Join(dir, "*.txt"))
		for _, f := range files { // Glob já vem em ordem
			if name := strings.TrimSuffix(filepath.Base(f), ".txt"); !seen[name] {
				seen[name] = true
				out = append(out, name)
			}
		}
	}
	if _, err := os.Stat(c.customLogo()); err == nil || c.Get("logo") == "custom" {
		out = append(out, "custom")
	}
	return append(out, "none")
}

// OwnLogo diz se o logo é seu (e pode ser editado).
func (c *Config) OwnLogo(name string) bool {
	if name == "custom" {
		return true
	}
	_, err := os.Stat(filepath.Join(c.userLogos(), name+".txt"))
	return err == nil
}

// LogoText é o desenho do logo, para a prévia.
func (c *Config) LogoText(name string) string {
	if name == "none" {
		return ""
	}
	b, _ := os.ReadFile(c.logoPath(name))
	return string(b)
}

func (c *Config) editor() (string, error) {
	for _, e := range []string{os.Getenv("VISUAL"), os.Getenv("EDITOR"), "nvim", "micro", "nano"} {
		if e != "" && c.Has(e) {
			return e, nil
		}
	}
	return "", errors.New("nenhum editor encontrado (instale o micro ou o nano)")
}

// EditLogo abre um logo seu no editor. Salvo vazio, o arquivo é apagado.
func (c *Config) EditLogo(name string) error {
	if !c.OwnLogo(name) {
		return errors.New("este logo é do projeto: crie um novo")
	}
	return c.edit(c.logoPath(name))
}

// NewLogo cria o próximo logo livre (meu-1, meu-2...) e abre no editor. Devolve o
// nome, ou "" se nada foi salvo.
func (c *Config) NewLogo() (string, error) {
	if err := os.MkdirAll(c.userLogos(), 0o755); err != nil {
		return "", err
	}
	for n := 1; ; n++ {
		name := "meu-" + strconv.Itoa(n)
		path := filepath.Join(c.userLogos(), name+".txt")
		if _, err := os.Stat(path); err == nil {
			continue
		}
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			return "", err
		}
		err := c.edit(path)
		if _, stat := os.Stat(path); stat != nil {
			name = ""
		}
		return name, err
	}
}

func (c *Config) edit(path string) error {
	editor, err := c.editor()
	if err == nil {
		err = c.Run(editor, path)
	}
	if b, read := os.ReadFile(path); read == nil && len(bytes.TrimSpace(b)) == 0 {
		os.Remove(path)
	}
	return err
}
