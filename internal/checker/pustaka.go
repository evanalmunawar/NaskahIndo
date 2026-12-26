package checker

import (
	"fmt"
	"regexp"

	"naskahindo/internal/parser"
)

// Nama header dan tautan dibatasi agar tidak bisa menyisipkan kode atau opsi compiler.
var (
	polaHeader = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_./+-]*$`)
	polaTautan = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.+-]*$`)
	polaNamaC  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

func tipePustaka(t string) bool {
	return t == "angka" || t == "desimal" || t == "teks" || t == "logika" || t == "penunjuk"
}

// daftarPustaka mencatat fungsi C agar bisa dipanggil seperti fungsi biasa.
func (v *pemeriksa) daftarPustaka(p *parser.Program) error {
	v.luar = map[string]*parser.Fungsi{}
	for _, l := range p.Pustaka {
		salah := func(baris int, format string, a ...any) error {
			err := fmt.Errorf("baris %d: "+format, append([]any{baris}, a...)...)
			if l.Berkas != "" {
				return fmt.Errorf("%s: %w", l.Berkas, err)
			}
			return err
		}
		if !polaHeader.MatchString(l.Header) {
			return salah(l.Baris, "nama header %q tidak sah", l.Header)
		}
		if l.Tautan != "" && !polaTautan.MatchString(l.Tautan) {
			return salah(l.Baris, "nama tautan %q tidak sah", l.Tautan)
		}
		for _, f := range l.Fungsi {
			_, biasa := v.fungsi[f.Nama]
			if biasa || v.luar[f.Nama] != nil || bawaan[f.Nama] != nil || v.struktur[f.Nama] != nil {
				return salah(f.Baris, "nama %q sudah dipakai", f.Nama)
			}
			if !polaNamaC.MatchString(f.Nama) || f.Nama == "main" {
				return salah(f.Baris, "%q bukan nama fungsi C yang sah", f.Nama)
			}
			if f.Hasil != "" && !tipePustaka(f.Hasil) {
				return salah(f.Baris, "fungsi pustaka tidak bisa mengembalikan %s", f.Hasil)
			}
			for _, a := range f.Param {
				if !tipePustaka(a.Tipe) {
					return salah(f.Baris, "fungsi pustaka tidak bisa menerima %s", a.Tipe)
				}
			}
			v.luar[f.Nama] = f
		}
	}
	return nil
}
