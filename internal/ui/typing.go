package ui

// Modo de digitação da aba Ferr.: ao tocar na busca, a tela encolhe antes de o
// teclado subir e deixa o resto em branco. O Termux descarta linhas em branco em
// vez de empurrar o desenho para cima, então nada pula.

// minTypingHeight: em tela mais baixa que isso não há o que encolher.
const minTypingHeight = 24

type typing struct {
	w, h int // tamanho da tela no toque; h = 0 quando não está digitando
}

// startTyping entra no modo depois do toque na busca.
func (a *App) startTyping() {
	if a.typing.h == 0 && a.H >= minTypingHeight {
		a.typing = typing{a.W, a.H}
		a.Resize(a.W, a.H)
	}
}

// endTyping sai quando o teclado fecha (a tela volta a crescer) ou o aparelho gira.
func (a *App) endTyping(w, h int) {
	if a.typing.h != 0 && (w != a.typing.w || h >= a.typing.h && h > a.H) {
		a.typing = typing{}
	}
}

// typingRows é a altura usada enquanto se digita: menos da metade, que é o que sobra
// com o teclado aberto.
func (a *App) typingRows() int { return min(a.typing.h*45/100, a.H) }
