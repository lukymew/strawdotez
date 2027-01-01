package app

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
)

// Option é um valor possível de uma opção e o nome para mostrar.
type Option struct{ Value, Name string }

// Config lê e grava as opções do chezmoi ([data] em chezmoi.toml), como o `straw config`.
type Config struct {
	Home, Env string
	Backups   *Backups
	Run       func(name string, args ...string) error // roda mostrando a saída
	Has       func(program string) bool
	Install   func(pkg string) error
}

func (c *Config) path() string  { return filepath.Join(c.Home, configFile) }
func (c *Config) share() string { return filepath.Join(c.Home, ".local", "share", "strawdotez") }

// Keys são as opções que fazem sentido no ambiente.
func (c *Config) Keys() []string {
	if c.Env == "termux" {
		return []string{"lang", "shell", "theme", "font", "logo", "prompt", "device", "banner", "hushlogin", "keyboard"}
	}
	return []string{"lang", "prompt"}
}

var defaults = map[string]string{"shell": "bash", "font": "default", "theme": "default",
	"prompt": "default", "logo": "obscure", "device": "cell", "banner": "true", "hushlogin": "true", "keyboard": "false"}

func isBool(key string) bool { return key == "banner" || key == "hushlogin" || key == "keyboard" }

// dataLines devolve as linhas do arquivo e o intervalo [início, fim) da seção [data].
func dataLines(content string) (lines []string, start, end int) {
	lines = strings.Split(content, "\n")
	start, end = -1, len(lines)
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if start < 0 && t == "[data]" {
			start = i + 1
		} else if start >= 0 && strings.HasPrefix(t, "[") {
			end = i
			break
		}
	}
	return lines, start, end
}

func keyOf(line string) (string, string) {
	k, v, ok := strings.Cut(line, "=")
	if !ok {
		return "", ""
	}
	return strings.TrimSpace(k), strings.Trim(strings.TrimSpace(v), `"`)
}

// Get devolve o valor atual (ou o padrão).
func (c *Config) Get(key string) string {
	b, _ := os.ReadFile(c.path())
	lines, start, end := dataLines(string(b))
	for i := start; start >= 0 && i < end; i++ {
		if k, v := keyOf(lines[i]); k == key && v != "" {
			return v
		}
	}
	return defaults[key]
}

func plainOptions(values ...string) []Option {
	out := make([]Option, len(values))
	for i, v := range values {
		out[i] = Option{v, v}
	}
	return out
}

// tsv lê themes.tsv e fonts.tsv (id TAB nome), gerados pelo chezmoi.
func (c *Config) tsv(file string) []Option {
	b, _ := os.ReadFile(filepath.Join(c.share(), file))
	var out []Option
	for _, ln := range strings.Split(string(b), "\n") {
		if id, name, ok := strings.Cut(ln, "\t"); ok {
			out = append(out, Option{id, name})
		}
	}
	return out
}

// Options são os valores aceitos.
func (c *Config) Options(key string) []Option {
	switch key {
	case "lang":
		return plainOptions("pt", "en")
	case "shell":
		return plainOptions("bash", "zsh")
	case "device":
		return plainOptions("cell", "tablet")
	case "prompt":
		return plainOptions("default", "starship")
	case "banner", "hushlogin", "keyboard":
		return plainOptions("true", "false")
	case "theme":
		return c.tsv("themes.tsv")
	case "font":
		return c.tsv("fonts.tsv")
	case "logo":
		return plainOptions(c.logoNames()...)
	}
	return nil
}

// set grava a opção no [data], sem mexer no resto do arquivo.
func (c *Config) set(key, value string) error {
	b, err := os.ReadFile(c.path())
	if err != nil {
		return err
	}
	lines, start, end := dataLines(string(b))
	if start < 0 {
		return errors.New("chezmoi.toml sem a seção [data]; rode: chezmoi init")
	}
	lit := `"` + value + `"`
	if isBool(key) {
		lit = value
	}
	line := "    " + key + " = " + lit
	found := false
	for i := start; i < end; i++ {
		if k, _ := keyOf(lines[i]); k == key {
			lines[i], found = line, true
		}
	}
	if !found {
		lines = slices.Insert(lines, start, line)
	}
	fi, err := os.Stat(c.path())
	if err != nil {
		return err
	}
	return restore(c.path(), entry{mode: fi.Mode().Perm(), data: []byte(strings.Join(lines, "\n"))})
}

// ErrReverted: a troca de tema ou fonte falhou e tudo voltou como estava.
var ErrReverted = errors.New("nada mudou")

// Apply faz um backup, grava as opções e roda o chezmoi apply uma vez.
func (c *Config) Apply(changes map[string]string) error {
	for key, value := range changes { // confere tudo antes de mexer em algo
		if !slices.Contains(c.Keys(), key) || !slices.ContainsFunc(c.Options(key), func(o Option) bool { return o.Value == value }) {
			return fmt.Errorf("valor inválido: %s=%s", key, value)
		}
	}
	if _, err := c.Backups.Create(); err != nil {
		return err // sem backup, não muda nada
	}
	undo, err := c.guard(changes)
	if err != nil {
		return err
	}
	if undo != nil {
		// Ctrl+C derruba o chezmoi, não o straw: assim ainda dá para desfazer
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
		defer signal.Stop(sig)
	}
	if err := c.applyChanges(changes); err != nil {
		if undo == nil {
			return err
		}
		if uerr := undo(); uerr != nil {
			return errors.Join(err, uerr)
		}
		return fmt.Errorf("%w: %v", ErrReverted, err)
	}
	return nil
}

func (c *Config) applyChanges(changes map[string]string) error {
	for _, key := range c.Keys() {
		if value, ok := changes[key]; ok {
			if err := c.change(key, value); err != nil {
				return err
			}
		}
	}
	return c.Run("chezmoi", "apply")
}

// termuxFiles são os arquivos apagados antes do apply, por opção.
var termuxFiles = map[string]string{"theme": ".termux/colors.properties", "font": ".termux/font.ttf"}

// guard guarda o chezmoi.toml e o tema ou a fonte atuais e devolve como voltar a eles.
// Sem tema nem fonte na mudança, devolve nil.
func (c *Config) guard(changes map[string]string) (func() error, error) {
	var paths []string
	for _, key := range []string{"theme", "font"} {
		if _, ok := changes[key]; ok {
			paths = append(paths, filepath.Join(c.Home, termuxFiles[key]))
		}
	}
	if paths == nil {
		return nil, nil
	}
	saved := map[string]*entry{} // nil = não existia
	for _, p := range append(paths, c.path()) {
		fi, err := os.Lstat(p)
		if errors.Is(err, os.ErrNotExist) {
			saved[p] = nil
			continue
		}
		if err != nil {
			return nil, err
		}
		e := &entry{mode: fi.Mode().Perm()}
		if fi.Mode()&os.ModeSymlink != 0 {
			e.link, err = os.Readlink(p)
		} else {
			e.data, err = os.ReadFile(p)
		}
		if err != nil {
			return nil, err
		}
		saved[p] = e
	}
	return func() error {
		var failed []error
		for p, e := range saved {
			if e != nil {
				failed = append(failed, restore(p, *e))
			} else if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
				failed = append(failed, err)
			}
		}
		c.Run("chezmoi", "apply") // reaplica a opção antiga; se falhar, os arquivos já voltaram
		return errors.Join(failed...)
	}, nil
}

// change grava uma opção e prepara o que o apply precisa.
func (c *Config) change(key, value string) error {
	if err := c.set(key, value); err != nil {
		return err
	}
	if key == "prompt" && value == "starship" && !c.Has("starship") {
		if err := c.Install("starship"); err != nil {
			return err
		}
	}
	if key == "logo" && value == "custom" {
		own := filepath.Join(c.Home, ".config", "strawdotez", "logo.txt")
		if _, err := os.Stat(own); err != nil {
			base, _ := os.ReadFile(filepath.Join(c.share(), "logos", "obscure.txt"))
			os.MkdirAll(filepath.Dir(own), 0o755)
			if err := os.WriteFile(own, base, 0o644); err != nil {
				return err
			}
		}
	}
	// tema e fonte são copiados por um script; sem o arquivo, o chezmoi não pergunta nada
	if f, ok := termuxFiles[key]; ok {
		os.Remove(filepath.Join(c.Home, f))
	}
	return nil
}

// As opções das telas em Go que são só ligado/desligado viram um arquivo vazio.
func flagFile(home, name string) string {
	return filepath.Join(home, ".config", "strawdotez", name)
}

func flag(home, name string) bool {
	_, err := os.Stat(flagFile(home, name))
	return err == nil
}

func setFlag(home, name string, on bool) error {
	path := flagFile(home, name)
	if !on {
		err := os.Remove(path)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, nil, 0o644)
}

// Emoji diz se o usuário ligou os emojis (desligados por padrão).
func Emoji(home string) bool { return flag(home, "emoji") }

// SetEmoji liga ou desliga os emojis das telas em Go.
func SetEmoji(home string, on bool) error { return setFlag(home, "emoji", on) }

// SwipeScroll são as abas em que arrastar o dedo só rola a tela, em vez de mover a
// seleção. Sem escolha gravada, só o Backup rola.
func SwipeScroll(home string) map[string]bool {
	b, err := os.ReadFile(flagFile(home, "swipe"))
	if err != nil {
		return map[string]bool{"backup": true}
	}
	out := map[string]bool{}
	for _, area := range strings.Fields(string(b)) {
		out[area] = true
	}
	return out
}

// SetSwipeScroll grava as abas em que arrastar só rola.
func SetSwipeScroll(home string, areas map[string]bool) error {
	var list []string
	for area, on := range areas {
		if on {
			list = append(list, area)
		}
	}
	slices.Sort(list)
	path := flagFile(home, "swipe")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(strings.Join(list, "\n")+"\n"), 0o644)
}

// Stats diz se o rodapé mostra os indicadores (RAM e tempo de abrir a aba).
func Stats(home string) bool { return flag(home, "stats") }

// SetStats liga ou desliga os indicadores.
func SetStats(home string, on bool) error { return setFlag(home, "stats", on) }

// Prefetch diz se o menu já consulta o Status em segundo plano ao abrir.
func Prefetch(home string) bool { return flag(home, "prefetch") }

// SetPrefetch liga ou desliga a consulta adiantada.
func SetPrefetch(home string, on bool) error { return setFlag(home, "prefetch", on) }

func storeViewFile(home string) string { return flagFile(home, "store-view") }

// StoreView é o jeito de mostrar a Loja ("" = lista).
func StoreView(home string) string {
	b, _ := os.ReadFile(storeViewFile(home))
	return strings.TrimSpace(string(b))
}

// SetStoreView grava o jeito de mostrar a Loja.
func SetStoreView(home, view string) error {
	if err := os.MkdirAll(filepath.Dir(storeViewFile(home)), 0o755); err != nil {
		return err
	}
	return os.WriteFile(storeViewFile(home), []byte(view+"\n"), 0o644)
}

func themeFile(home string) string { return filepath.Join(home, ".config", "strawdotez", "theme") }

// MenuTheme é o tema das telas do straw ("" = cores do terminal).
func MenuTheme(home string) string {
	b, _ := os.ReadFile(themeFile(home))
	return strings.TrimSpace(string(b))
}

// SetMenuTheme grava o tema das telas. Não mexe nas cores do terminal.
func SetMenuTheme(home, id string) error {
	if err := os.MkdirAll(filepath.Dir(themeFile(home)), 0o755); err != nil {
		return err
	}
	return os.WriteFile(themeFile(home), []byte(id+"\n"), 0o644)
}

// TourSeen diz se a apresentação da primeira abertura já foi vista.
func TourSeen(home string) bool { return flag(home, "tour") }

// SetTourSeen grava que ela foi vista.
func SetTourSeen(home string) error { return setFlag(home, "tour", true) }
