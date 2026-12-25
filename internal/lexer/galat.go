package lexer

import "fmt"

// Galat adalah kesalahan penulisan beserta posisinya.
type Galat struct {
	Baris, Kolom int // Kolom mulai dari 1, dihitung per huruf
	Pesan        string
}

func (g *Galat) Error() string { return fmt.Sprintf("baris %d: %s", g.Baris, g.Pesan) }
