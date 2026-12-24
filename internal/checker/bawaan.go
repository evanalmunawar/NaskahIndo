package checker

import "naskahindo/internal/parser"

// bawaan adalah fungsi yang sudah disediakan bahasa.
var bawaan = map[string]*parser.Fungsi{
	"panjang":       {}, // diperiksa di daftar.go
	"tambahkan":     {},
	"daftar":        {},
	"tanya_teks":    buat("tanya_teks", "teks", "teks"),
	"tanya_angka":   buat("tanya_angka", "angka", "teks"),
	"tanya_desimal": buat("tanya_desimal", "desimal", "teks"),
	"acak":          buat("acak", "angka", "angka", "angka"),
}

func buat(nama, hasil string, tipe ...string) *parser.Fungsi {
	f := &parser.Fungsi{Nama: nama, Hasil: hasil}
	for _, t := range tipe {
		f.Param = append(f.Param, &parser.Param{Nama: t, Tipe: t})
	}
	return f
}
