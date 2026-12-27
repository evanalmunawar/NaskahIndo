package checker

import "naskahindo/internal/parser"

// bawaan adalah fungsi yang sudah disediakan bahasa.
var bawaan = map[string]*parser.Fungsi{
	"panjang":       {}, // diperiksa di daftar.go
	"tambahkan":     {},
	"hapus":         {},
	"kamus":         {},
	"ada":           {},
	"kunci":         {},
	"potong":        buat("potong", "teks", "teks", "angka", "angka"),
	"posisi":        buat("posisi", "angka", "teks", "teks"),
	"ganti":         buat("ganti", "teks", "teks", "teks", "teks"),
	"huruf_besar":   buat("huruf_besar", "teks", "teks"),
	"huruf_kecil":   buat("huruf_kecil", "teks", "teks"),
	"daftar":        {},
	"bebaskan":      {},
	"tanggal":       buat("tanggal", "tanggal", "angka", "angka", "angka"),
	"sekarang":      buat("sekarang", "tanggal"),
	"selisih_hari":  buat("selisih_hari", "angka", "tanggal", "tanggal"),
	"format":        buat("format", "teks", "tanggal", "teks"),
	"rupiah":        buat("rupiah", "teks", "desimal"),
	"uang":          buat("uang", "teks", "desimal", "teks"),
	"teks":          {},
	"jendela":       buat("jendela", "", "teks", "angka", "angka"),
	"berjalan":      buat("berjalan", "logika"),
	"tombol":        buat("tombol", "logika", "teks"),
	"bersihkan":     buat("bersihkan", "", "teks"),
	"kotak":         buat("kotak", "", "desimal", "desimal", "desimal", "desimal", "teks"),
	"judul":         buat("judul", "", "teks"),
	"perbarui":      buat("perbarui", ""),
	"tulis_file":    buat("tulis_file", "", "teks", "teks"),
	"tambah_file":   buat("tambah_file", "", "teks", "teks"),
	"pisah":         buat("pisah", "daftar teks", "teks", "teks"),
	"baca_file":     buat("baca_file", "teks", "teks"),
	"baca_baris":    buat("baca_baris", "daftar teks", "teks"),
	"ada_file":      buat("ada_file", "logika", "teks"),
	"bisa_baca":     buat("bisa_baca", "logika", "teks"),
	"bisa_angka":    buat("bisa_angka", "logika", "teks"),
	"bisa_desimal":  buat("bisa_desimal", "logika", "teks"),
	"angka":         buat("angka", "angka", "teks"),
	"desimal":       buat("desimal", "desimal", "teks"),
	"tanya_teks":    buat("tanya_teks", "teks", "teks"),
	"tanya_angka":   buat("tanya_angka", "angka", "teks"),
	"tanya_desimal": buat("tanya_desimal", "desimal", "teks"),
	"keluar":        buat("keluar", "", "angka"),
	"argumen":       buat("argumen", "daftar teks"),
	"acak":          buat("acak", "angka", "angka", "angka"),
}

func buat(nama, hasil string, tipe ...string) *parser.Fungsi {
	f := &parser.Fungsi{Nama: nama, Hasil: hasil}
	for _, t := range tipe {
		f.Param = append(f.Param, &parser.Param{Nama: t, Tipe: t})
	}
	return f
}

var grafis = map[string]bool{"jendela": true, "berjalan": true, "tombol": true, "bersihkan": true, "kotak": true, "judul": true, "perbarui": true}
