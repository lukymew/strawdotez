package app

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// DiffRow é uma diferença: a linha como está na cópia e como está agora. O número 0
// quer dizer que aquele lado não tem a linha.
type DiffRow struct {
	OldN, NewN int
	Old, New   string
	Same, Gap  bool // linha de contexto; trecho pulado
}

// maxDiffCells limita a memória da comparação (linhas da cópia × linhas de agora).
const maxDiffCells = 4_000_000

// Read lê um arquivo da cópia e o compara com o de agora, só lendo: devolve as
// diferenças e o texto guardado. Sem linhas diferentes (atalho, binário ou só a
// permissão mudou) as diferenças vêm vazias; atalho e binário vêm sem texto. A última
// cópia aberta fica na memória, para passar de um arquivo a outro sem demora.
func (b *Backups) Read(id, name string) ([]DiffRow, []string, error) {
	entries, err := b.opened(id)
	if err != nil {
		return nil, nil, err
	}
	for _, e := range entries {
		if e.name != name {
			continue
		}
		if countLines(e) < 0 {
			return nil, nil, nil
		}
		old := splitLines(e.data)
		p := filepath.Join(b.Home, e.name)
		fi, err := os.Lstat(p)
		if errors.Is(err, fs.ErrNotExist) {
			return nil, old, nil
		}
		if err != nil {
			return nil, nil, err
		}
		if !fi.Mode().IsRegular() {
			return nil, old, nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, nil, err
		}
		if countLines(entry{data: data}) < 0 {
			return nil, old, nil
		}
		return diffLines(old, splitLines(data)), old, nil
	}
	return nil, nil, errors.Join(fs.ErrNotExist, errors.New(name))
}

// opened devolve os arquivos da cópia, sem descompactar de novo a que já foi lida.
func (b *Backups) opened(id string) ([]entry, error) {
	fi, err := os.Stat(filepath.Join(b.Dir, filepath.Base(id)+suffix))
	if err != nil {
		return nil, err
	}
	stamp := id + " " + fi.ModTime().String() + " " + strconv.FormatInt(fi.Size(), 10)
	if stamp == b.stamp {
		return b.last, nil
	}
	entries, err := b.load(id)
	if err == nil {
		b.stamp, b.last = stamp, entries
	}
	return entries, err
}

// Context põe n linhas iguais antes e depois de cada trecho diferente, para quem lê
// se localizar. old é o texto guardado; Gap marca o que foi pulado.
func Context(old []string, rows []DiffRow, n int) []DiffRow {
	var out []DiffRow
	usedOld, usedNew := 0, 0
	same := func(from, to int) {
		for i := from; i < to && i < len(old); i++ {
			out = append(out, DiffRow{OldN: i + 1, NewN: i + 1 - usedOld + usedNew, Old: old[i], New: old[i], Same: true})
		}
	}
	for k, r := range rows {
		gap := r.NewN - 1 - usedNew // linhas iguais desde a diferença anterior
		if r.OldN > 0 {
			gap = r.OldN - 1 - usedOld
		}
		switch {
		case k == 0:
			if gap > n {
				out = append(out, DiffRow{Gap: true})
			}
			same(usedOld+max(gap-n, 0), usedOld+gap)
		case gap > 2*n:
			same(usedOld, usedOld+n)
			out = append(out, DiffRow{Gap: true})
			same(usedOld+gap-n, usedOld+gap)
		default:
			same(usedOld, usedOld+gap)
		}
		usedOld, usedNew = usedOld+gap, usedNew+gap
		if r.OldN > 0 {
			usedOld = r.OldN
		}
		if r.NewN > 0 {
			usedNew = r.NewN
		}
		out = append(out, r)
	}
	if len(rows) > 0 {
		same(usedOld, usedOld+n)
		if len(old)-usedOld > n {
			out = append(out, DiffRow{Gap: true})
		}
	}
	return out
}

func splitLines(data []byte) []string {
	if len(data) == 0 {
		return nil
	}
	return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
}

// diffLines devolve só o que difere, pela maior sequência comum de linhas. Num trecho
// trocado, a linha que saiu e a que entrou vêm na mesma DiffRow.
func diffLines(old, cur []string) []DiffRow {
	start := 0
	for start < len(old) && start < len(cur) && old[start] == cur[start] {
		start++
	}
	n, m := len(old)-start, len(cur)-start
	for n > 0 && m > 0 && old[start+n-1] == cur[start+m-1] {
		n, m = n-1, m-1
	}
	a, b := old[start:start+n], cur[start:start+m]

	var common []int32 // common[i*(m+1)+j]: linhas em comum de a[i:] e b[j:]
	if (n+1)*(m+1) <= maxDiffCells {
		common = make([]int32, (n+1)*(m+1))
		for i := n - 1; i >= 0; i-- {
			for j := m - 1; j >= 0; j-- {
				k := i*(m+1) + j
				if a[i] == b[j] {
					common[k] = common[k+m+2] + 1
				} else {
					common[k] = max(common[k+m+1], common[k+1])
				}
			}
		}
	}

	var out []DiffRow
	var gone, came []int
	flush := func() {
		for k := range max(len(gone), len(came)) {
			var r DiffRow
			if k < len(gone) {
				r.OldN, r.Old = start+gone[k]+1, a[gone[k]]
			}
			if k < len(came) {
				r.NewN, r.New = start+came[k]+1, b[came[k]]
			}
			out = append(out, r)
		}
		gone, came = nil, nil
	}
	i, j := 0, 0
	for i < n || j < m {
		switch {
		case common != nil && i < n && j < m && a[i] == b[j]:
			flush()
			i, j = i+1, j+1
		case j >= m || (i < n && (common == nil || common[(i+1)*(m+1)+j] >= common[i*(m+1)+j+1])):
			gone = append(gone, i)
			i++
		default:
			came = append(came, j)
			j++
		}
	}
	flush()
	return out
}
