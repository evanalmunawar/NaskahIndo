package checker

import (
	"fmt"
	"strconv"

	"naskahindo/internal/parser"
)

// Periksa menentukan tipe setiap ekspresi.
func Periksa(p *parser.Program) error {
	for _, e := range p.Tampilkan {
		if err := periksa(e); err != nil {
			return err
		}
	}
	return nil
}

func periksa(e *parser.Ekspresi) error {
	salah := func(pesan string) error { return fmt.Errorf("baris %d: %s", e.Baris, pesan) }
	switch e.Op {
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
		if err := periksa(e.Kiri); err != nil {
			return err
		}
		if e.Kiri.Tipe == "teks" {
			return salah("teks tidak bisa dinegatifkan")
		}
		e.Tipe = e.Kiri.Tipe
	default:
		if err := periksa(e.Kiri); err != nil {
			return err
		}
		if err := periksa(e.Kanan); err != nil {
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
