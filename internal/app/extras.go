package app

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Colors lê as cores que o Termux está usando ("background", "color1"...). Sem o
// arquivo (ou fora do Termux), devolve vazio.
func (c *Config) Colors() map[string]string {
	b, _ := os.ReadFile(filepath.Join(c.Home, ".termux", "colors.properties"))
	out := map[string]string{}
	for _, ln := range strings.Split(string(b), "\n") {
		// o formato .properties aceita "=" ou ":" e comenta com "#" ou "!"
		if ln = strings.TrimSpace(ln); strings.HasPrefix(ln, "#") || strings.HasPrefix(ln, "!") {
			continue
		}
		if i := strings.IndexAny(ln, "=:"); i > 0 {
			out[strings.TrimSpace(ln[:i])] = strings.TrimSpace(ln[i+1:])
		}
	}
	return out
}

// ThemeColors são as cores de um tema que ainda não foi aplicado, para a prévia.
func (c *Config) ThemeColors(id string) map[string]string {
	b, _ := os.ReadFile(filepath.Join(c.share(), "theme-colors.tsv"))
	for _, ln := range strings.Split(string(b), "\n") {
		name, list, ok := strings.Cut(ln, "\t")
		if !ok || name != id {
			continue
		}
		out := map[string]string{}
		for _, pair := range strings.Fields(list) {
			if k, v, ok := strings.Cut(pair, "="); ok {
				out[k] = v
			}
		}
		return out
	}
	return nil
}

// EditLogo abre o logo próprio num editor; na primeira vez, parte do logo padrão.
func (c *Config) EditLogo() error {
	own := filepath.Join(c.Home, ".config", "strawdotez", "logo.txt")
	if err := c.ensureLogo(own); err != nil {
		return err
	}
	for _, editor := range []string{os.Getenv("EDITOR"), "nvim", "micro", "nano"} {
		if editor != "" && c.Has(editor) {
			return c.Run(editor, own)
		}
	}
	return errors.New("nenhum editor encontrado (instale o micro ou o nano)")
}

func (c *Config) ensureLogo(path string) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	base, _ := os.ReadFile(filepath.Join(c.share(), "logos", "obscure.txt"))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, base, 0o644)
}

// SSHKey devolve a chave pública do GitHub. Sem chave, cria uma com o ssh-keygen
// (que pergunta a senha); uma chave que já existe nunca é trocada.
func (c *Config) SSHKey() (string, error) {
	key := filepath.Join(c.Home, ".ssh", "id_ed25519")
	if _, err := os.Stat(key + ".pub"); errors.Is(err, os.ErrNotExist) {
		if !c.Has("ssh-keygen") {
			return "", errors.New("falta o ssh-keygen: pkg install openssh")
		}
		if err := os.MkdirAll(filepath.Dir(key), 0o700); err != nil {
			return "", err
		}
		if err := c.Run("ssh-keygen", "-t", "ed25519", "-f", key); err != nil {
			return "", err
		}
	}
	b, err := os.ReadFile(key + ".pub")
	return strings.TrimSpace(string(b)), err
}
