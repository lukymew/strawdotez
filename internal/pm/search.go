package pm

import (
	"strings"

	"github.com/lukymew/strawdotez/internal/proc"
)

// Found é um pacote achado na busca do gerenciador.
type Found struct {
	Pkg, Desc string
}

// maxFound limita a lista (a busca de uma letra devolve milhares).
const maxFound = 40

// ValidName diz se s pode ser nome de pacote (minúsculas, números e + . _ -).
// Serve para não passar texto estranho ao gerenciador.
// Começa com letra ou número, para nunca virar uma opção do gerenciador.
func ValidName(s string) bool {
	if s == "" || len(s) > 100 {
		return false
	}
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c >= 'a' && c <= 'z', c >= '0' && c <= '9':
		case i > 0 && strings.IndexByte("+._-", c) >= 0:
		default:
			return false
		}
	}
	return true
}

// ParseApt lê a saída de `apt-cache search` ("nome - descrição"), um por linha.
// Os nomes que começam com a busca vêm primeiro.
func ParseApt(out, query string) []Found {
	var first, rest []Found
	for _, ln := range strings.Split(out, "\n") {
		name, desc, ok := strings.Cut(ln, " - ")
		name = strings.TrimSpace(name)
		if !ok || !ValidName(name) {
			continue
		}
		f := Found{Pkg: name, Desc: strings.TrimSpace(desc)}
		if strings.HasPrefix(name, query) {
			first = append(first, f)
		} else {
			rest = append(rest, f)
		}
	}
	all := append(first, rest...)
	if len(all) > maxFound {
		all = all[:maxFound]
	}
	return all
}

// ParseApk lê a saída de `apk search -v` ("nome-versão - descrição" ou só "nome-versão").
func ParseApk(out, query string) []Found {
	var lines []string
	for _, ln := range strings.Split(out, "\n") {
		ln = strings.TrimSpace(ln)
		if ln == "" {
			continue
		}
		name, desc, _ := strings.Cut(ln, " - ")
		// tira a versão: o último trecho depois de "-" que começa com número (e o -rN)
		parts := strings.Split(strings.TrimSpace(name), "-")
		for len(parts) > 1 && len(parts[len(parts)-1]) > 0 && (parts[len(parts)-1][0] >= '0' && parts[len(parts)-1][0] <= '9' || (parts[len(parts)-1][0] == 'r' && len(parts[len(parts)-1]) > 1 && parts[len(parts)-1][1] >= '0' && parts[len(parts)-1][1] <= '9')) {
			parts = parts[:len(parts)-1]
		}
		lines = append(lines, strings.Join(parts, "-")+" - "+desc)
	}
	return ParseApt(strings.Join(lines, "\n"), query)
}

// Search procura pacotes no repositório do ambiente (termux e apt usam apt-cache, apk usa apk).
// Devolve nil se o ambiente não é suportado ou a busca falha. query precisa ser ValidName.
func Search(env, query string) []Found {
	if !ValidName(query) {
		return nil
	}
	switch env {
	case "termux", "apt":
		out, err := proc.Command("apt-cache", "search", "--names-only", query).Output()
		if err != nil {
			return nil
		}
		return ParseApt(string(out), query)
	case "apk":
		out, err := proc.Command("apk", "search", "-v", query).Output()
		if err != nil {
			return nil
		}
		return ParseApk(string(out), query)
	}
	return nil
}
