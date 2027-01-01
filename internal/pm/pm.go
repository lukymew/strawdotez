// Package pm consulta o gerenciador de pacotes do ambiente.
package pm

import (
	"fmt"
	"os"
	"strings"

	"github.com/lukymew/strawdotez/internal/proc"
)

// Installed diz se o pacote já está instalado (termux e apt usam dpkg, apk usa apk).
func Installed(env, pkg string) bool {
	switch env {
	case "termux", "apt":
		out, err := proc.Command("dpkg-query", "-W", "-f=${Status}", pkg).Output()
		return err == nil && string(out) == "install ok installed"
	case "apk":
		out, err := proc.Command("apk", "info", "-e", pkg).Output()
		return err == nil && strings.TrimSpace(string(out)) != ""
	}
	return false
}

// Label é o comando de instalar que as telas mostram. Ambiente desconhecido usa o do Termux.
func Label(env string) string {
	switch env {
	case "apt":
		return "apt install"
	case "apk":
		return "apk add"
	}
	return "pkg install"
}

// Install instala os pacotes mostrando a saída do gerenciador. Fora do Termux
// usa sudo quando não é root.
func Install(env string, pkgs []string) error {
	var args []string
	switch env {
	case "termux":
		args = append([]string{"pkg", "install", "-y"}, pkgs...)
	case "apt":
		args = append([]string{"apt-get", "install", "-y"}, pkgs...)
	case "apk":
		args = append([]string{"apk", "add"}, pkgs...)
	default:
		return fmt.Errorf("ambiente não suportado")
	}
	if env != "termux" && os.Geteuid() != 0 {
		if _, err := proc.LookPath("sudo"); err == nil {
			args = append([]string{"sudo"}, args...)
		}
	}
	c := proc.Command(args[0], args[1:]...)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	return c.Run()
}

// InstalledSet devolve quais dos pacotes já estão instalados, chamando o gerenciador
// uma vez só (perguntar um por um abre um processo por pacote, o que é lento no Android).
func InstalledSet(env string, pkgs []string) map[string]bool {
	var out []byte
	var err error
	switch env {
	case "termux", "apt":
		out, err = proc.Command("dpkg-query", "-W", "-f=${Package}\t${Status}\n").Output()
	case "apk":
		out, err = proc.Command("apk", "info").Output()
	default:
		return map[string]bool{}
	}
	if err != nil {
		return map[string]bool{}
	}
	return parseInstalled(env, string(out), pkgs)
}

// parseInstalled lê a lista do dpkg-query ("nome\tstatus") ou do apk info ("nome").
func parseInstalled(env, out string, pkgs []string) map[string]bool {
	all := map[string]bool{}
	for _, ln := range strings.Split(out, "\n") {
		if env == "apk" {
			all[strings.TrimSpace(ln)] = true
			continue
		}
		if name, status, ok := strings.Cut(ln, "\t"); ok && status == "install ok installed" {
			all[name] = true
		}
	}
	found := map[string]bool{}
	for _, p := range pkgs {
		if all[p] {
			found[p] = true
		}
	}
	return found
}
