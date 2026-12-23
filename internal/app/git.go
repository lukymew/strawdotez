package app

import (
	"errors"
	"os"
	"strings"
	"time"

	"github.com/lukymew/strawdotez/internal/proc"
)

// O git da fonte, para baixar, salvar e enviar sem sair do menu.

// gitTimeout: rede parada não pode travar o menu.
const gitTimeout = 90 * time.Second

// gitRun roda o git na fonte sem nunca pedir senha: sem credencial, falha com o motivo.
func gitRun(args ...string) (string, error) {
	c := proc.Command("chezmoi", append([]string{"--no-pager", "--color=false", "--no-tty", "git", "--"}, args...)...)
	c.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_SSH_COMMAND=ssh -o BatchMode=yes")
	var out strings.Builder
	c.Stdout, c.Stderr = &out, &out
	c.WaitDelay = time.Second
	if err := c.Start(); err != nil {
		return "", err
	}
	stop := time.AfterFunc(gitTimeout, func() { c.Process.Kill() })
	defer stop.Stop()
	if err := c.Wait(); err != nil {
		if s := strings.TrimSpace(out.String()); s != "" {
			err = errors.New(s)
		}
		return "", err
	}
	return out.String(), nil
}

// ErrSecret: há um arquivo novo com cara de senha ou chave.
var ErrSecret = errors.New("secret")

// Git faz uma ação na fonte: "pull", "changes", "commit", "unsent", "push" ou "log".
func (r *Repo) Git(op string) (string, error) {
	run := r.GitRun
	if run == nil {
		run = gitRun
	}
	changes := func() (string, error) { return run("status", "--porcelain", "--untracked-files=all") }
	switch op {
	case "pull":
		return run("pull", "--ff-only")
	case "changes":
		return changes()
	case "commit":
		s, err := changes()
		if err != nil {
			return "", err
		}
		for _, l := range lines(s) {
			// só os arquivos novos: os que já estão no repositório foram aceitos antes
			if (strings.HasPrefix(l, "??") || strings.HasPrefix(l, "A")) && len(l) > 3 && looksSecret(l[3:]) {
				return l[3:], ErrSecret
			}
		}
		if _, err := run("add", "-A"); err != nil {
			return "", err
		}
		return run("commit", "-m", "Atualiza os dotfiles pelo straw")
	case "unsent":
		return run("log", "--oneline", "--no-decorate", "@{u}..")
	case "push":
		return run("push")
	case "log":
		return run("log", "--oneline", "--no-decorate", "-n", "40")
	}
	return "", errors.New("git: " + op)
}
