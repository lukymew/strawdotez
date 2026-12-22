package ui

// O Termux pinta as bordas em volta das letras (e atrás da barra do Android) com a cor
// de fundo do terminal. Sem trocá-la, um tema com fundo próprio fica com faixas pretas.

// screenReset devolve ao terminal o fundo que ele tinha.
const screenReset = "\x1b]111\x07"

// screenColor é a sequência que pinta o terminal todo com o fundo do tema.
func (t Theme) screenColor() string {
	switch {
	case !t.Color:
		return ""
	case t.Palette.screen == "":
		return screenReset
	}
	return "\x1b]11;" + t.Palette.screen + "\x07"
}
