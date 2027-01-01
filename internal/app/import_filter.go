package app

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Um arquivo importado vem de fora. Dele só entra o que um backup deste projeto deve ter:
// os arquivos que o chezmoi gerencia e as escolhas do straw config. Isso limita onde se
// escreve, não o que está escrito: um .bashrc importado continua rodando como shell.

// optionalFiles saem da lista do chezmoi conforme as opções, mas podem vir de outro aparelho.
var optionalFiles = []string{".termux/colors.properties", ".termux/font.ttf", ".hushlogin"}

// importKeys são as escolhas aceitas do chezmoi.toml de fora. target e device ficam os deste
// aparelho.
var importKeys = []string{"lang", "shell", "font", "theme", "prompt", "logo", "banner", "hushlogin",
	"keyboard", "addons_off", "name", "email"}

var (
	simpleValue = regexp.MustCompile(`^[A-Za-z0-9_. -]*$`)
	// nome e e-mail: qualquer texto que não feche a aspa nem escape nada
	textValue = regexp.MustCompile(`^[^"\\\x00-\x1f]*$`)
)

// importable separa o que pode entrar na lista de cópias e conta os arquivos ignorados.
func (b *Backups) importable(entries []entry) (out []entry, skipped int, err error) {
	managed, err := b.Files()
	if err != nil {
		return nil, 0, err
	}
	allowed := append(slices.Clone(managed), optionalFiles...)
	for _, e := range entries {
		switch {
		case e.link != "": // atalho de fora pode apontar para qualquer lugar
			skipped++
		case e.name == configFile:
			merged, ok, err := b.mergeConfig(e.data)
			if err != nil {
				return nil, 0, err
			}
			if !ok {
				skipped++
				continue
			}
			out = append(out, merged)
		case slices.Contains(allowed, e.name):
			out = append(out, e)
		default:
			skipped++
		}
	}
	return out, skipped, nil
}

// mergeConfig põe as escolhas do arquivo de fora no chezmoi.toml deste aparelho; o resto
// (que pode mandar rodar comandos) é descartado. ok=false se aqui não há onde pôr.
func (b *Backups) mergeConfig(theirs []byte) (entry, bool, error) {
	path := filepath.Join(b.Home, configFile)
	mine, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return entry{}, false, nil
	}
	if err != nil {
		return entry{}, false, err
	}
	fi, err := os.Stat(path)
	if err != nil {
		return entry{}, false, err
	}
	lines, start, end := dataLines(string(mine))
	if start < 0 {
		return entry{}, false, nil
	}
	from, fstart, fend := dataLines(string(theirs))
	for i := fstart; fstart >= 0 && i < fend; i++ {
		key, raw, ok := strings.Cut(strings.TrimSpace(from[i]), "=")
		key, raw = strings.TrimSpace(key), strings.TrimSpace(raw)
		if !ok || !slices.Contains(importKeys, key) || !safeValue(key, raw) {
			continue
		}
		at := -1
		for j := start; j < end; j++ {
			if k, _ := keyOf(lines[j]); k == key {
				at = j
			}
		}
		switch {
		case at < 0:
			lines = slices.Insert(lines, start, "    "+key+" = "+raw)
			end++
		default:
			if _, now, _ := strings.Cut(lines[at], "="); strings.TrimSpace(now) != raw {
				lines[at] = "    " + key + " = " + raw
			}
		}
	}
	return entry{name: configFile, mode: fi.Mode().Perm(), data: []byte(strings.Join(lines, "\n"))}, true, nil
}

// safeValue aceita true, false ou um texto entre aspas sem nada que escape delas.
func safeValue(key, raw string) bool {
	if raw == "true" || raw == "false" {
		return true
	}
	if len(raw) < 2 || raw[0] != '"' || raw[len(raw)-1] != '"' {
		return false
	}
	v := raw[1 : len(raw)-1]
	if key == "name" || key == "email" {
		return textValue.MatchString(v)
	}
	return simpleValue.MatchString(v)
}
