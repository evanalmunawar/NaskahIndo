package checker

import (
	"fmt"
	"strconv"

	"naskahindo/internal/parser"
)

type variabel struct {
	nomor int
	tipe  string
}

type pemeriksa map[string]variabel

// Periksa menentukan tipe setiap ekspresi dan variabel.
func Periksa(p *parser.Program) error {
	v := pemeriksa{}
	for _, c := range p.Perintah {
		if err := v.periksa(c.Nilai); err != nil {
			return err
		}
		if c.Nama == "" {
			continue
		}
		lama, ada := v[c.Nama]
		if !ada {
			lama = variabel{len(v), c.Nilai.Tipe}
			v[c.Nama] = lama
			c.Baru = true
		} else if lama.tipe != c.Nilai.Tipe && !(lama.tipe == "desimal" && c.Nilai.Tipe == "angka") {
			return fmt.Errorf("baris %d: variabel %q bertipe %s, tidak bisa diisi %s", c.Nilai.Baris, c.Nama, lama.tipe, c.Nilai.Tipe)
		}
		c.Nomor = lama.nomor
	}
	return nil
}

func (v pemeriksa) periksa(e *parser.Ekspresi) error {
	salah := func(pesan string) error { return fmt.Errorf("baris %d: %s", e.Baris, pesan) }
	switch e.Op {
	case "var":
		x, ada := v[e.Isi]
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
	case "teks":
		e.Tipe = e.Op
	case "negatif":
		if err := v.periksa(e.Kiri); err != nil {
			return err
		}
		if e.Kiri.Tipe == "teks" {
			return salah("teks tidak bisa dinegatifkan")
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
		if a == "teks" || b == "teks" {
			return salah(fmt.Sprintf("operasi %q tidak bisa dipakai pada teks", e.Op))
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
