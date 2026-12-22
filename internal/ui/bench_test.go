package ui

import "testing"

// Quanto custa montar a tela do menu (roda a cada toque).
func BenchmarkTela(b *testing.B) {
	a := newApp(110, 30)
	a.show(1)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a.View()
	}
}
