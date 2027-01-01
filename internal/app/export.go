package app

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Levar uma cópia para outro aparelho: exportar gera um arquivo só, na pasta de
// downloads; importar coloca esse arquivo na lista de cópias. Importar não muda
// nenhum arquivo da HOME: isso só acontece no Restaurar.

const (
	exportPrefix = "strawdotez-backup-"
	maxImport    = 20 << 20 // um backup de dotfiles é pequeno
)

var (
	// ErrNoExport: não há arquivo exportado para importar.
	ErrNoExport = errors.New("nenhum arquivo exportado")
	// ErrImported: o conteúdo já está na lista.
	ErrImported = errors.New("cópia já importada")
	// ErrExportPartial: exportou, mas sem os Scripts e ajustes (passaria do limite).
	ErrExportPartial = errors.New("exportado sem os arquivos do usuário")
	// ErrExportTooBig: nem sem eles o arquivo poderia ser importado.
	ErrExportTooBig = errors.New("cópia grande demais para exportar")
)

// exportDir é a pasta de downloads do Android, quando o Termux tem acesso a ela
// (termux-setup-storage); senão, a HOME.
func (b *Backups) exportDir() string {
	d := filepath.Join(b.Home, "storage", "downloads")
	if fi, err := os.Stat(d); err == nil && fi.IsDir() {
		return d
	}
	return b.Home
}

// Export copia a cópia id para a pasta de downloads e devolve onde ficou. Um arquivo
// que Import recusaria pelo tamanho não é gravado: vai sem os arquivos do usuário
// (ErrExportPartial, com o caminho) ou não vai (ErrExportTooBig).
func (b *Backups) Export(id string) (string, error) {
	data, err := os.ReadFile(filepath.Join(b.Dir, filepath.Base(id)+suffix))
	if err != nil {
		return "", err
	}
	var partial error
	if len(data) > maxImport {
		if data, err = b.withoutUserFiles(id); err != nil {
			return "", err
		}
		partial = ErrExportPartial
	}
	when, _, _ := strings.Cut(id, "_")
	p := filepath.Join(b.exportDir(), exportPrefix+when+suffix)
	if err := os.WriteFile(p, data, 0o600); err != nil {
		return "", err
	}
	return b.short(p), partial
}

func (b *Backups) withoutUserFiles(id string) ([]byte, error) {
	entries, err := b.load(id)
	if err != nil {
		return nil, err
	}
	entries = slices.DeleteFunc(entries, func(e entry) bool { return isUserFile(e.name) })
	var buf bytes.Buffer
	if err := write(&buf, entries); err != nil {
		return nil, err
	}
	if buf.Len() > maxImport {
		return nil, ErrExportTooBig
	}
	return buf.Bytes(), nil
}

func (b *Backups) short(p string) string {
	if rel, err := filepath.Rel(b.Home, p); err == nil && filepath.IsLocal(rel) {
		return "~/" + rel
	}
	return p
}

// newestExport procura nos downloads e na HOME o arquivo exportado mais novo (o nome
// leva a data).
func (b *Backups) newestExport() string {
	var found []string
	for _, d := range []string{b.exportDir(), b.Home} {
		m, _ := filepath.Glob(filepath.Join(d, exportPrefix+"*"+suffix))
		found = append(found, m...)
	}
	if len(found) == 0 {
		return ""
	}
	return slices.MaxFunc(found, func(x, y string) int {
		return strings.Compare(filepath.Base(x), filepath.Base(y))
	})
}

// Import coloca o arquivo exportado mais novo na lista, como a cópia mais recente, e
// devolve de onde ele veio e
// quantos arquivos ficaram de fora (ver importable). O arquivo é lido inteiro e conferido antes.
func (b *Backups) Import() (string, int, error) {
	src := b.newestExport()
	if src == "" {
		return "", 0, ErrNoExport
	}
	f, err := os.Open(src)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	if fi, err := f.Stat(); err != nil || fi.Size() > maxImport {
		return "", 0, fmt.Errorf("arquivo grande demais: %s", b.short(src))
	}
	entries, err := decode(io.LimitReader(f, maxImport))
	if err != nil {
		return "", 0, err
	}
	if len(entries) == 0 {
		return "", 0, errors.New("arquivo vazio")
	}
	if err := checkLinks(entries); err != nil {
		return "", 0, err
	}
	entries, skipped, err := b.importable(entries)
	if err != nil {
		return "", 0, err
	}
	if len(entries) == 0 {
		return "", 0, errors.New("nenhum arquivo de backup do strawdotez")
	}
	sum := checksum(entries)
	old, err := b.List()
	if err != nil {
		return "", 0, err
	}
	if slices.ContainsFunc(old, func(k Backup) bool { return k.sum == sum }) {
		return "", 0, ErrImported
	}
	if err := b.store(entries, sum); err != nil {
		return "", 0, err
	}
	b.prune()
	return b.short(src), skipped, nil
}

// checkLinks recusa um arquivo que escreveria através de um atalho que ele mesmo
// cria (um jeito de sair da HOME).
func checkLinks(entries []entry) error {
	links := map[string]bool{}
	for _, e := range entries {
		if e.link != "" {
			links[filepath.Clean(e.name)] = true
		}
	}
	for _, e := range entries {
		for d := filepath.Dir(filepath.Clean(e.name)); d != "."; d = filepath.Dir(d) {
			if links[d] {
				return fmt.Errorf("caminho inválido no backup: %q", e.name)
			}
		}
	}
	return nil
}

func checksum(entries []entry) string {
	h := sha256.New()
	for _, e := range entries {
		fmt.Fprintf(h, "%q %q %o %d\n", e.name, e.link, e.mode, len(e.data))
		h.Write(e.data)
	}
	return fmt.Sprintf("%x", h.Sum(nil))[:12]
}
