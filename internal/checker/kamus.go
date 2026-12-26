package checker

import (
	"fmt"
	"strings"
)

func adalahKamus(t string) bool { return strings.HasPrefix(t, "kamus ") }

// bagianKamus memecah "kamus K N" menjadi tipe kunci dan tipe nilai.
func bagianKamus(t string) (kunci, nilai string) {
	kunci, nilai, _ = strings.Cut(strings.TrimPrefix(t, "kamus "), " ")
	return kunci, nilai
}

func (v *pemeriksa) cekKamus(t string, baris int) error {
	kunci, nilai := bagianKamus(t)
	if kunci != "teks" && kunci != "angka" {
		return fmt.Errorf("baris %d: kunci kamus hanya teks atau angka, bukan %s", baris, kunci)
	}
	if !dasar(nilai) && v.struktur[nilai] == nil {
		return fmt.Errorf("baris %d: nilai kamus tidak bisa bertipe %q", baris, nilai)
	}
	return nil
}
