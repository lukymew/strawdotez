// Package ui é a interface de terminal do straw, feita só com a biblioteca padrão.
package ui

import (
	"bytes"
	"unicode/utf8"
)

// KeyKind diz que tecla foi apertada.
type KeyKind int

const (
	KRune KeyKind = iota
	KUp
	KDown
	KPgUp
	KPgDn
	KHome
	KEnd
	KEnter
	KEsc
	KTab
	KBackspace
	KSpace
	KCtrlC
	KCtrlU
	KClick // toque: X e Y são a coluna e a linha, a partir de 0
	KWheelUp
	KWheelDown
	KNone // evento de mouse que ignoramos
	KLeft
	KRight
)

// Key é uma tecla; R só vale em KRune.
type Key struct {
	Kind KeyKind
	R    rune
	X, Y int // no toque; X também ao deslizar
}

// ParseKeys converte o que o terminal mandou em teclas. Um ESC sozinho é Esc.
func ParseKeys(b []byte) []Key {
	var out []Key
	for len(b) > 0 {
		c := b[0]
		switch {
		case c == 0x1b:
			if len(b) == 1 {
				out = append(out, Key{Kind: KEsc})
				b = b[1:]
				continue
			}
			if b[1] == '[' || b[1] == 'O' {
				if len(b) > 2 && b[1] == '[' && b[2] == '<' {
					if k, n := mouse(b[3:]); n > 0 {
						if k.Kind != KNone {
							out = append(out, k)
						}
						b = b[3+n:]
						continue
					}
				}
				k, n := csi(b[2:])
				if k.Kind != KRune || n > 0 {
					if k.Kind != KRune {
						out = append(out, k)
					}
					b = b[2+n:]
					continue
				}
			}
			out = append(out, Key{Kind: KEsc})
			b = b[1:]
		case c == '\r' || c == '\n':
			out = append(out, Key{Kind: KEnter})
			b = b[1:]
		case c == '\t':
			out = append(out, Key{Kind: KTab})
			b = b[1:]
		case c == 0x7f || c == 0x08:
			out = append(out, Key{Kind: KBackspace})
			b = b[1:]
		case c == 0x03:
			out = append(out, Key{Kind: KCtrlC})
			b = b[1:]
		case c == 0x15:
			out = append(out, Key{Kind: KCtrlU})
			b = b[1:]
		case c == ' ':
			out = append(out, Key{Kind: KSpace})
			b = b[1:]
		case c < 0x20:
			b = b[1:]
		default:
			r, n := utf8.DecodeRune(b)
			if r != utf8.RuneError {
				out = append(out, Key{Kind: KRune, R: r})
			}
			b = b[n:]
		}
	}
	return out
}

// mouse lê o resto de uma sequência SGR (ESC [ < botão;coluna;linha M ou m).
// O toque conta ao soltar (m). n é quantos bytes consumiu; 0 se a sequência não está completa.
func mouse(b []byte) (Key, int) {
	var v [3]int
	i := 0
	for n, c := range b {
		switch {
		case c >= '0' && c <= '9':
			v[i] = v[i]*10 + int(c-'0')
		case c == ';' && i < 2:
			i++
		case c == 'M' || c == 'm':
			switch {
			case v[0] == 64 && c == 'M':
				return Key{Kind: KWheelUp, X: v[1] - 1}, n + 1
			case v[0] == 65 && c == 'M':
				return Key{Kind: KWheelDown, X: v[1] - 1}, n + 1
			case v[0] == 0 && c == 'm':
				return Key{Kind: KClick, X: v[1] - 1, Y: v[2] - 1}, n + 1
			}
			return Key{Kind: KNone}, n + 1
		default:
			return Key{Kind: KNone}, n + 1
		}
	}
	return Key{Kind: KNone}, 0
}

// splitPartial separa uma sequência de mouse cortada no fim da leitura, para juntar
// com a próxima. Sem isso, o ESC solto seria lido como Esc e fecharia a tela.
func splitPartial(b []byte) (ready, rest []byte) {
	i := bytes.LastIndexByte(b, 0x1b)
	if i < 0 {
		return b, nil
	}
	tail := b[i:]
	if len(tail) < 3 || tail[1] != '[' || tail[2] != '<' {
		return b, nil
	}
	if _, n := mouse(tail[3:]); n > 0 {
		return b, nil
	}
	return b[:i], tail
}

// csi lê o resto de uma sequência ESC [ ... ou ESC O ...; n é quantos bytes consumiu.
func csi(b []byte) (Key, int) {
	for i, c := range b {
		if c >= 0x40 && c <= 0x7e { // byte final
			switch c {
			case 'A':
				return Key{Kind: KUp}, i + 1
			case 'B':
				return Key{Kind: KDown}, i + 1
			case 'C':
				return Key{Kind: KRight}, i + 1
			case 'D':
				return Key{Kind: KLeft}, i + 1
			case 'H':
				return Key{Kind: KHome}, i + 1
			case 'F':
				return Key{Kind: KEnd}, i + 1
			case '~':
				switch string(b[:i]) {
				case "5":
					return Key{Kind: KPgUp}, i + 1
				case "6":
					return Key{Kind: KPgDn}, i + 1
				case "1", "7":
					return Key{Kind: KHome}, i + 1
				case "4", "8":
					return Key{Kind: KEnd}, i + 1
				}
			}
			return Key{Kind: KRune}, i + 1 // sequência que ignoramos (Delete etc.)
		}
	}
	return Key{Kind: KRune}, 0
}
