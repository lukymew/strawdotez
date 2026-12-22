package app

import (
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/lukymew/strawdotez/internal/data"
)

// Choice é uma ação sobre um item.
type Choice struct {
	Key  string   // mensagem do botão (sem o prefixo straw_)
	Args []string // subcomando do straw em bash
	Pkgs []string // ou pacotes para instalar
	// ou arquivos para aplicar, ou um projeto para baixar
	Files []string
	Clone string
	Safe  bool // não muda nada sozinha: dispensa o 2º toque
}

// Item é uma linha da Loja, dos Perfis ou dos Scripts.
type Item struct {
	Title   string
	Group   string // "new", "project" ou "mine"
	Desc    string
	On      *bool // ligado ou desligado (só na Loja)
	Choices []Choice
}

// Catalog lê o que existe no aparelho. Quem executa é o straw em bash (ou o pacote pm).
type Catalog struct {
	Home, Env string
	Data      func() *data.Data
	Off       func() []string // extras do projeto desligados
}

func (c *Catalog) share() string { return filepath.Join(c.Home, ".local", "share", "strawdotez") }

// Items devolve as linhas da aba ("store", "profiles" ou "scripts").
func (c *Catalog) Items(tab string) []Item {
	switch tab {
	case "store":
		return c.addons()
	case "profiles":
		return c.profiles()
	case "scripts":
		return c.scripts()
	}
	return nil
}

func newItem(kind string) Item {
	return Item{Group: "new", Choices: []Choice{{Key: "new_" + kind, Args: []string{kind, "new"}, Safe: true}}}
}

func toggle(id string, on bool, group, desc string) Item {
	choice := Choice{Key: "do_on", Args: []string{"store", "on", id}}
	if on {
		choice = Choice{Key: "do_off", Args: []string{"store", "off", id}}
	}
	return Item{Title: id, Group: group, Desc: desc, On: &on, Choices: []Choice{choice}}
}

func (c *Catalog) addons() []Item {
	out := []Item{newItem("store")}
	off := c.Off()
	b, _ := os.ReadFile(filepath.Join(c.share(), "addons.tsv"))
	for _, ln := range strings.Split(string(b), "\n") {
		if f := strings.Split(ln, "\t"); len(f) >= 2 {
			out = append(out, toggle(f[0], !slices.Contains(off, f[0]), "project", f[1]))
		}
	}
	files, _ := filepath.Glob(filepath.Join(c.Home, ".config", "strawdotez", "addons", "*.sh*"))
	sort.Strings(files)
	for _, f := range files {
		name := filepath.Base(f)
		if n, ok := strings.CutSuffix(name, ".sh"); ok {
			out = append(out, toggle(n, true, "mine", ""))
		} else if n, ok := strings.CutSuffix(name, ".sh.off"); ok {
			out = append(out, toggle(n, false, "mine", ""))
		}
	}
	return out
}

func (c *Catalog) profiles() []Item {
	out := []Item{newItem("profiles")}
	d := c.Data()
	for _, p := range d.Profiles {
		if len(p.Only) > 0 && !slices.Contains(p.Only, c.Env) {
			continue
		}
		var pkgs []string
		for _, id := range p.Modules {
			for _, m := range d.Modules {
				if m.ID == id {
					pkgs = append(pkgs, m.Pkgs(c.Env)...)
				}
			}
		}
		if len(pkgs) == 0 {
			continue
		}
		slices.Sort(pkgs)
		out = append(out, Item{Title: p.ID, Group: "project", Desc: p.Desc,
			Choices: []Choice{{Key: "do_install", Pkgs: slices.Compact(pkgs)}}})
	}
	files, _ := filepath.Glob(filepath.Join(c.Home, ".config", "strawdotez", "profiles", "*.txt"))
	sort.Strings(files)
	for _, f := range files {
		n := strings.TrimSuffix(filepath.Base(f), ".txt")
		out = append(out, Item{Title: n, Group: "mine", Choices: []Choice{
			{Key: "do_install", Args: []string{"profiles", "install", n}},
			{Key: "do_edit", Args: []string{"profiles", "edit", n}, Safe: true},
		}})
	}
	return out
}

// scriptDesc lê a linha "# desc.pt: ..." do script.
func scriptDesc(path, lang string) string {
	b, _ := os.ReadFile(path)
	if lang != "pt" {
		lang = "en"
	}
	for _, ln := range strings.Split(string(b), "\n") {
		if d, ok := strings.CutPrefix(ln, "# desc."+lang+": "); ok {
			return d
		}
	}
	return ""
}

func (c *Catalog) scripts() []Item {
	out := []Item{newItem("scripts")}
	lang := c.Data().Lang
	mine := map[string]bool{} // os seus têm prioridade sobre os do projeto, como no bash
	add := func(dir, group string) {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			n := e.Name()
			if e.IsDir() || group == "project" && mine[n] {
				continue
			}
			mine[n] = true
			out = append(out, Item{Title: n, Group: group, Desc: scriptDesc(filepath.Join(dir, n), lang),
				Choices: []Choice{{Key: "do_run", Args: []string{"scripts", "run", n}}}})
		}
	}
	add(filepath.Join(c.Home, "Scripts"), "mine")
	add(filepath.Join(c.share(), "scripts"), "project")
	return out
}
