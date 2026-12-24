package checker

import (
	"fmt"
	"maps"
	"strconv"

	"naskahindo/internal/parser"
)

type variabel struct {
	nomor int
	tipe  string
}

type pemeriksa struct {
	nama   map[string]variabel
	jumlah int // banyak variabel di seluruh program
}

// Periksa menentukan tipe setiap ekspresi dan variabel.
func Periksa(p *parser.Program) error {
	v := &pemeriksa{nama: map[string]variabel{}}
	return v.blok(p.Perintah)
}

// blok memeriksa perintah. Variabel yang dibuat di dalamnya hilang saat blok selesai.
func (v *pemeriksa) blok(daftar []*parser.Perintah) error {
	luar := maps.Clone(v.nama)
	defer func() { v.nama = luar }()

	for _, c := range daftar {
		if err := v.periksa(c.Nilai); err != nil {
			return err
		}
		switch c.Jenis {
		case "jika":
			if c.Nilai.Tipe != "logika" {
				return fmt.Errorf("baris %d: syarat 'jika' harus benar/salah", c.Nilai.Baris)
			}
			if err := v.blok(c.Maka); err != nil {
				return err
			}
			if err := v.blok(c.Lain); err != nil {
				return err
			}
		case "selama":
			if c.Nilai.Tipe != "logika" {
				return fmt.Errorf("baris %d: syarat 'selama' harus benar/salah", c.Nilai.Baris)
			}
			if err := v.blok(c.Maka); err != nil {
				return err
			}
		case "ulangi":
			if err := v.periksa(c.Sampai); err != nil {
				return err
			}
			if c.Nilai.Tipe != "angka" || c.Sampai.Tipe != "angka" {
				return fmt.Errorf("baris %d: batas 'ulangi' harus angka bulat", c.Nilai.Baris)
			}
			if _, ada := v.nama[c.Nama]; ada {
				return fmt.Errorf("baris %d: nama %q sudah dipakai variabel lain", c.Nilai.Baris, c.Nama)
			}
			c.Nomor = v.jumlah
			v.jumlah++
			v.nama[c.Nama] = variabel{c.Nomor, "angka"}
			err := v.blok(c.Maka)
			delete(v.nama, c.Nama)
			if err != nil {
				return err
			}
		case "isi":
			lama, ada := v.nama[c.Nama]
			if !ada {
				lama = variabel{v.jumlah, c.Nilai.Tipe}
				v.jumlah++
				v.nama[c.Nama] = lama
				c.Baru = true
			} else if lama.tipe != c.Nilai.Tipe && !(lama.tipe == "desimal" && c.Nilai.Tipe == "angka") {
				return fmt.Errorf("baris %d: variabel %q bertipe %s, tidak bisa diisi %s", c.Nilai.Baris, c.Nama, lama.tipe, c.Nilai.Tipe)
			}
			c.Nomor = lama.nomor
		}
	}
	return nil
}

func (v *pemeriksa) periksa(e *parser.Ekspresi) error {
	salah := func(pesan string) error { return fmt.Errorf("baris %d: %s", e.Baris, pesan) }
	switch e.Op {
	case "var":
		x, ada := v.nama[e.Isi]
		if !ada {
			return salah(fmt.Sprintf("variabel %q belum dibuat", e.Isi))
		}
		e.Tipe, e.Nomor = x.tipe, x.nomor
	case "angka":
		if _, err := strconv.ParseInt(e.Isi, 10, 64); err != nil {
			return salah("angka terlalu besar")
		}
		e.Tipe = "angka"
	case "desimal":
		if _, err := strconv.ParseFloat(e.Isi, 64); err != nil {
			return salah("angka terlalu besar")
		}
		e.Tipe = e.Op
	case "teks", "logika":
		e.Tipe = e.Op
	case "bukan":
		if err := v.periksa(e.Kiri); err != nil {
			return err
		}
		if e.Kiri.Tipe != "logika" {
			return salah("'bukan' hanya untuk benar/salah")
		}
		e.Tipe = "logika"
	case "negatif":
		if err := v.periksa(e.Kiri); err != nil {
			return err
		}
		if e.Kiri.Tipe != "angka" && e.Kiri.Tipe != "desimal" {
			return salah("hanya angka yang bisa dinegatifkan")
		}
		e.Tipe = e.Kiri.Tipe
	default:
		if err := v.periksa(e.Kiri); err != nil {
			return err
		}
		if err := v.periksa(e.Kanan); err != nil {
			return err
		}
		a, b := e.Kiri.Tipe, e.Kanan.Tipe
		bilangan := func(t string) bool { return t == "angka" || t == "desimal" }
		keduanyaBilangan := bilangan(a) && bilangan(b)
		var cocok bool
		switch e.Op {
		case "dan", "atau":
			cocok = a == "logika" && b == "logika"
		case "==", "!=":
			cocok = keduanyaBilangan || a == b
		default:
			cocok = keduanyaBilangan
		}
		if !cocok {
			return salah(fmt.Sprintf("operasi %q tidak bisa dipakai pada %s dan %s", e.Op, a, b))
		}
		switch e.Op {
		case "dan", "atau", "==", "!=", "<", ">", "<=", ">=":
			e.Tipe = "logika"
			return nil
		}
		e.Tipe = "angka"
		if a == "desimal" || b == "desimal" {
			if e.Op == "%" {
				return salah("'%' hanya untuk angka bulat")
			}
			e.Tipe = "desimal"
		}
		if e.Op == "/" {
			e.Tipe = "desimal" // pembagian selalu memberi nilai asli
		}
	}
	return nil
}
