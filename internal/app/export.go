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

// Levar uma cópia para outro aparelho: exportar gera um arquivo só, em ~/straw-backup,
// que só o usuário lê; importar coloca um arquivo desses na lista de cópias. Importar não
// muda nenhum arquivo da HOME: isso só acontece no Restaurar.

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

// importDirs são onde procurar um arquivo exportado: a pasta das exportações, os downloads
// do Android (quando o Termux tem acesso) e a HOME, para os que vêm de outro aparelho.
func (b *Backups) importDirs() []string {
	return []string{filepath.Join(b.Home, BackupDir), filepath.Join(b.Home, "storage", "downloads"), b.Home}
}

// writeExport grava o arquivo com permissão só do usuário, mesmo que a pasta já existisse.
func (b *Backups) writeExport(name string, data []byte) (string, error) {
	dir := filepath.Join(b.Home, BackupDir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(dir, "tmp-*") // nasce 0600
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", err
	}
	p := filepath.Join(dir, name)
	return p, os.Rename(tmp.Name(), p)
}

// Export copia a cópia id para ~/straw-backup e devolve onde ficou. Um arquivo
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
	p, err := b.writeExport(exportPrefix+when+suffix, data)
	if err != nil {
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

// exports são os arquivos exportados que há, do mais novo para o mais antigo (o nome leva
// a data).
func (b *Backups) exports() []string {
	var found []string
	for _, d := range b.importDirs() {
		m, _ := filepath.Glob(filepath.Join(d, exportPrefix+"*"+suffix))
		found = append(found, m...)
	}
	slices.SortStableFunc(found, func(x, y string) int {
		return strings.Compare(filepath.Base(y), filepath.Base(x))
	})
	return found
}

// ownSums identifica o conteúdo das cópias deste aparelho, com e sem os arquivos do
// usuário: um arquivo igual é exportação daqui, não há o que importar.
func (b *Backups) ownSums(list []Backup) map[string]bool {
	own := map[string]bool{}
	for _, k := range list {
		entries, err := b.load(k.ID)
		if err != nil {
			continue
		}
		own[checksum(entries)] = true
		own[checksum(slices.DeleteFunc(entries, func(e entry) bool { return isUserFile(e.name) }))] = true
	}
	return own
}

// readExport lê o arquivo inteiro e confere antes de qualquer coisa.
func (b *Backups) readExport(src string) ([]entry, error) {
	f, err := os.Open(src)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if fi, err := f.Stat(); err != nil || fi.Size() > maxImport {
		return nil, fmt.Errorf("arquivo grande demais: %s", b.short(src))
	}
	entries, err := decode(io.LimitReader(f, maxImport))
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, errors.New("arquivo vazio")
	}
	return entries, checkLinks(entries)
}

// Import coloca o arquivo exportado mais novo que não seja deste aparelho na lista, como a
// cópia mais recente, e devolve de onde ele veio e quantos arquivos ficaram de fora (ver
// importable).
func (b *Backups) Import() (string, int, error) {
	found := b.exports()
	if len(found) == 0 {
		return "", 0, ErrNoExport
	}
	old, err := b.List()
	if err != nil {
		return "", 0, err
	}
	own := b.ownSums(old)
	for _, src := range found {
		entries, err := b.readExport(src)
		if err != nil {
			return "", 0, err
		}
		if own[checksum(entries)] {
			continue
		}
		entries, skipped, err := b.importable(entries)
		if err != nil {
			return "", 0, err
		}
		if len(entries) == 0 {
			return "", 0, errors.New("nenhum arquivo de backup do strawdotez")
		}
		sum := checksum(entries)
		if slices.ContainsFunc(old, func(k Backup) bool { return k.sum == sum }) {
			return "", 0, ErrImported
		}
		if err := b.store(entries, sum); err != nil {
			return "", 0, err
		}
		b.prune()
		return b.short(src), skipped, nil
	}
	return "", 0, ErrImported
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
