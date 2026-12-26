package checker

import (
	"fmt"

	"naskahindo/internal/parser"
)

// bebaskan memeriksa bebaskan(x): x harus variabel berisi daftar atau struktur.
func (v *pemeriksa) bebaskan(e *parser.Ekspresi) error {
	if len(e.Arg) != 1 || e.Arg[0].Op != "var" {
		return fmt.Errorf("baris %d: bentuknya bebaskan(namaVariabel)", e.Baris)
	}
	if err := v.periksa(e.Arg[0]); err != nil {
		return err
	}
	if e.Arg[0].Tipe == "penunjuk" {
		return fmt.Errorf("baris %d: penunjuk dibebaskan dengan fungsi dari pustakanya, bukan 'bebaskan'", e.Baris)
	}
	if t := e.Arg[0].Tipe; !adalahDaftar(t) && !adalahKamus(t) && v.struktur[t] == nil {
		return fmt.Errorf("baris %d: %s tidak perlu dibebaskan, hanya daftar, kamus, dan struktur", e.Baris, t)
	}
	return nil
}
