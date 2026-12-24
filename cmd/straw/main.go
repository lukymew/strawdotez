// straw: comando único do strawdotez. Sem argumentos abre a tela inicial.
// Telas ainda não portadas para Go delegam ao script bash (plano B).
package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/lukymew/strawdotez/internal/app"
	"github.com/lukymew/strawdotez/internal/cli"
	"github.com/lukymew/strawdotez/internal/data"
	"github.com/lukymew/strawdotez/internal/pm"
	"github.com/lukymew/strawdotez/internal/proc"
	"github.com/lukymew/strawdotez/internal/tools"
	"github.com/lukymew/strawdotez/internal/ui"
)

// version é preenchida no build: -ldflags "-X main.version=v1.2.0".
var version = "dev"

func main() {
	os.Exit(cli.Run(version, os.Args[1:], home))
}

// bashScript é o caminho do straw em bash.
func bashScript() string {
	if p := os.Getenv("STRAW_BASH"); p != "" {
		return p
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".local", "bin", "straw")
}

// delegate roda o straw em bash com o subcomando. STRAW_NO_BIN evita que ele volte para cá.
func delegate(sub ...string) error {
	c := proc.Command("bash", append([]string{bashScript()}, sub...)...)
	c.Env = append(os.Environ(), "STRAW_NO_BIN=1")
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	return c.Run()
}

// quiet roda o straw em bash sem usar a tela. Sem entrada, uma pergunta do chezmoi
// vira erro, e quem chamou repete no terminal.
func quiet(sub ...string) error {
	c := proc.Command("bash", append([]string{bashScript()}, sub...)...)
	c.Env = append(os.Environ(), "STRAW_NO_BIN=1", "STRAW_QUIET=1")
	_, err := c.CombinedOutput()
	return err
}

// open abre o item escolhido na tela inicial.
func open(d *data.Data, item string) error {
	// Config e Loja mudam arquivos: sem backup, não abre.
	if item == "config" || item == "config-bash" || item == "store" || item == "update" || item == "apply" || item == "menu" {
		if _, err := backups().Create(); err != nil {
			fmt.Println("\n" + d.M("bkp_fail", err.Error()))
			fmt.Print(d.M("continue") + " ")
			bufio.NewReader(os.Stdin).ReadString('\n')
			return nil
		}
	}
	switch item {
	case "tools":
		cli.RunTools(nil)
		return nil
	case "about":
		return about(d)
	case "config-bash":
		return delegate("config")
	case "doctor":
		return pause(d, delegate("doctor"))
	case "data": // só leitura
		return pause(d, run("chezmoi", "data"))
	case "git-status":
		return pause(d, run("chezmoi", "git", "status"))
	case "verify": // sai com erro quando há diferenças: não é falha
		fmt.Println()
		if run("chezmoi", "verify") != nil {
			fmt.Println(d.M("verify_diff"))
		} else {
			fmt.Println(d.M("verify_ok"))
		}
		return pause(d, nil)
	case "diff":
		return diff(d)
	case "update":
		return pause(d, delegate("update"))
	case "apply":
		return pause(d, run("chezmoi", "apply"))
	case "undo":
		return pause(d, undo(d))
	}
	return delegate(item)
}

// pause espera Enter para a saída poder ser lida.
func pause(d *data.Data, err error) error {
	if err != nil {
		fmt.Println("\n"+d.M("failed"), err)
	}
	fmt.Print("\n" + d.M("continue") + " ")
	bufio.NewReader(os.Stdin).ReadString('\n')
	return nil
}

// undo volta a última cópia (o estado atual é guardado antes).
func undo(d *data.Data) error {
	b := backups()
	list, err := b.List()
	if err != nil {
		return err
	}
	if len(list) == 0 {
		fmt.Println(d.M("undo_none"))
		return nil
	}
	if err := b.Restore(list[0].ID); err != nil {
		return err
	}
	fmt.Println(d.M("bkp_restored"))
	return nil
}

// editLogo abre um logo seu no editor; sem nome, cria um novo.
func editLogo(cfg *app.Config, d *data.Data, name string) error {
	var err error
	if name == "" {
		_, err = cfg.NewLogo()
	} else {
		err = cfg.EditLogo(name)
	}
	if err != nil {
		fmt.Println()
		return pause(d, err)
	}
	return nil
}

// sshKey mostra a chave do GitHub (criando, se faltar) e os passos.
func sshKey(d *data.Data, cfg *app.Config) error {
	fmt.Println()
	key, err := cfg.SSHKey()
	if err != nil {
		return pause(d, err)
	}
	fmt.Println("\n" + key + "\n")
	fmt.Println(d.M("ssh_steps"))
	fmt.Println("https://github.com/settings/keys")
	fmt.Println("ssh -T git@github.com")
	return pause(d, nil)
}

// about mostra a versão (e o aviso de versão nova) e a ajuda, e espera Enter antes de voltar.
func about(d *data.Data) error {
	fmt.Println()
	err := delegate("version")
	fmt.Println()
	if herr := delegate("help"); err == nil {
		err = herr
	}
	fmt.Print("\n" + d.M("continue") + " ")
	bufio.NewReader(os.Stdin).ReadString('\n')
	return err
}

func homeDir() string {
	h, _ := os.UserHomeDir()
	return h
}

func backups() *app.Backups { return app.NewBackups(homeDir()) }

// run roda um programa mostrando a saída (e deixando responder, se ele perguntar).
func run(name string, args ...string) error {
	c := proc.Command(name, args...)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	return c.Run()
}

// diff mostra o que o chezmoi mudaria (não altera nada) e espera Enter.
func diff(d *data.Data) error {
	fmt.Println()
	c := proc.Command("chezmoi", "diff", "--no-pager")
	c.Stdout, c.Stderr = os.Stdout, os.Stderr
	err := c.Run()
	fmt.Print("\n" + d.M("continue") + " ")
	bufio.NewReader(os.Stdin).ReadString('\n')
	return err
}

func home() int {
	d, err := data.Load(data.DefaultPath())
	if err != nil {
		fmt.Fprintln(os.Stderr, "straw:", err)
		return 1
	}
	env := data.DetectEnv(os.Getenv, os.ReadFile)
	if !cli.IsTTY() {
		return simple(d, env.Name, false)
	}
	if os.Getenv("STRAW_UI_SIMPLE") == "1" {
		return simple(d, env.Name, true)
	}
	th := ui.Theme{Color: os.Getenv("NO_COLOR") == "", Plain: cli.Plain(), Palette: cli.Palette()}
	manager := "pkg install"
	switch {
	case strings.Contains(env.Key, "alpine"):
		manager = "apk add"
	case strings.Contains(env.Key, "debian"), strings.Contains(env.Key, "ubuntu"):
		manager = "apt install"
	}
	info := ui.AppInfo{Env: env.Name, Manager: manager, Version: version}
	hooks := ui.AppHooks{Backups: backups()}
	if env.Key != "" {
		h := cli.Hooks(env.Key)
		hooks.Hooks, hooks.Tools = &h, tools.Build(d, env.Key)
	}
	cfg := &app.Config{Home: homeDir(), Env: env.Key, Backups: backups(),
		Run:     run,
		Has:     func(p string) bool { _, err := proc.LookPath(p); return err == nil },
		Install: func(p string) error { return pm.Install(env.Key, []string{p}) },
	}
	hooks.Config, hooks.Apply, hooks.Colors = cfg, cfg.Apply, cfg.Colors
	hooks.ThemeColors = cfg.ThemeColors
	hooks.SetEmoji = func(on bool) error { return app.SetEmoji(homeDir(), on) }
	hooks.StoreView = app.StoreView(homeDir())
	hooks.Tour = !app.TourSeen(homeDir())
	hooks.TourDone = func() error { return app.SetTourSeen(homeDir()) }
	hooks.Stats = app.Stats(homeDir())
	hooks.SetStats = func(on bool) error { return app.SetStats(homeDir(), on) }
	hooks.GitSend = app.GitSend(homeDir())
	hooks.SetGitSend = func(on bool) error { return app.SetGitSend(homeDir(), on) }
	hooks.Prefetch = app.Prefetch(homeDir())
	hooks.SetPrefetch = func(on bool) error { return app.SetPrefetch(homeDir(), on) }
	hooks.SwipeScroll = app.SwipeScroll(homeDir())
	hooks.SetSwipeScroll = func(areas map[string]bool) error { return app.SetSwipeScroll(homeDir(), areas) }
	hooks.SetView = func(v string) error { return app.SetStoreView(homeDir(), v) }
	hooks.SetTheme = func(id string) error { return app.SetMenuTheme(homeDir(), id) }
	current := d
	hooks.Open = func(id string) error {
		if name, ok := strings.CutPrefix(id, "logo-edit:"); ok {
			return editLogo(cfg, current, name)
		}
		switch id {
		case "logo-new":
			return editLogo(cfg, current, "")
		case "ssh":
			return sshKey(current, cfg)
		case "my-github":
			return myGitHub(current, env.Key)
		}
		return open(current, id)
	}
	hooks.Reload = func() (*data.Data, error) {
		nd, err := data.Load(data.DefaultPath())
		if err == nil {
			current = nd
		}
		return nd, err
	}
	hooks.Catalog = &app.Catalog{Home: homeDir(), Env: env.Key,
		Data: func() *data.Data { return current },
		Off:  func() []string { return strings.Fields(cfg.Get("addons_off")) },
	}
	hooks.Repo = app.NewRepo(homeDir())
	hooks.Uninstall = app.NewUninstaller(homeDir())
	hooks.Exec = func(c app.Choice) error {
		if c.Clone != "" {
			dir := app.CloneTarget(homeDir(), c.Clone)
			if dir == "" {
				return fmt.Errorf("URL: %s", c.Clone)
			}
			return run("git", "clone", "--", c.Clone, dir)
		}
		if len(c.Files) > 0 { // Sync: cópia antes de aplicar só os marcados
			if _, err := backups().Create(); err != nil {
				return err
			}
			args := []string{"apply", "--"}
			for _, f := range c.Files {
				args = append(args, filepath.Join(homeDir(), f))
			}
			return run("chezmoi", args...)
		}
		if len(c.Pkgs) > 0 {
			return pm.Install(env.Key, c.Pkgs)
		}
		if c.Args[0] == "store" && !c.Safe { // muda arquivos: sem backup, não roda
			if _, err := backups().Create(); err != nil {
				return err
			}
		}
		return delegate(c.Args...)
	}
	hooks.Quiet = func(c app.Choice) error {
		if _, err := backups().Create(); err != nil {
			return err
		}
		if len(c.Files) > 0 { // as perguntas já foram respondidas no menu
			args := []string{"apply", "--force", "--no-tty", "--"}
			for _, f := range c.Files {
				args = append(args, filepath.Join(homeDir(), f))
			}
			_, err := proc.Command("chezmoi", args...).CombinedOutput()
			return err
		}
		return quiet(c.Args...)
	}
	return ui.RunApp(d, info, th, hooks)
}

// simple lista os itens numerados; só lê a escolha se interactive.
func simple(d *data.Data, env string, interactive bool) int {
	in := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println(d.M("menu_header", env))
		for i, it := range ui.HomeItems {
			fmt.Printf("%d) %s\n", i+1, d.M(it.Key))
		}
		if !interactive || !in.Scan() {
			return 0
		}
		n, err := strconv.Atoi(strings.TrimSpace(in.Text()))
		if err != nil || n < 1 || n > len(ui.HomeItems) || ui.HomeItems[n-1].ID == "quit" {
			return 0
		}
		if err := open(d, ui.HomeItems[n-1].ID); err != nil {
			fmt.Fprintln(os.Stderr, "straw:", err)
		}
	}
}
