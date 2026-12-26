package checker

import (
	"fmt"
	"strings"

	"naskahindo/internal/parser"
)

func adalahDaftar(tipe string) bool { return strings.HasPrefix(tipe, "daftar ") }

// literal memeriksa [a, b, c]: semua isi harus setipe.
func (v *pemeriksa) literal(e *parser.Ekspresi) error {
	if len(e.Arg) == 0 {
		return fmt.Errorf("baris %d: daftar kosong ditulis 'daftar(angka)', 'daftar(teks)', dan seterusnya", e.Baris)
	}
	isi := ""
	for _, a := range e.Arg {
		if err := v.periksa(a); err != nil {
			return err
		}
		switch {
		case isi == "" && a.Tipe == "kosong":
			return fmt.Errorf("baris %d: isi pertama daftar tidak boleh 'kosong'", e.Baris)
		case a.Tipe == "" || adalahDaftar(a.Tipe):
			return fmt.Errorf("baris %d: daftar di dalam daftar belum didukung", e.Baris)
		case isi == "" || isi == "angka" && a.Tipe == "desimal":
			isi = a.Tipe
		case !muat(isi, a.Tipe):
			return fmt.Errorf("baris %d: isi daftar harus setipe, ada %s dan %s", e.Baris, isi, a.Tipe)
		}
	}
	e.Tipe = "daftar " + isi
	return nil
}

func (v *pemeriksa) indeks(e *parser.Ekspresi) error {
	if err := v.periksa(e.Kiri); err != nil {
		return err
	}
	if err := v.periksa(e.Kanan); err != nil {
		return err
	}
	if !adalahDaftar(e.Kiri.Tipe) || e.Kanan.Tipe != "angka" {
		return fmt.Errorf("baris %d: bentuknya daftar[angka bulat]", e.Baris)
	}
	e.Tipe = strings.TrimPrefix(e.Kiri.Tipe, "daftar ")
	return nil
}

// bawaanDaftar memeriksa 'panjang', 'tambahkan', dan 'hapus'.
func (v *pemeriksa) bawaanDaftar(e *parser.Ekspresi) error {
	butuh := map[string]int{"panjang": 1, "tambahkan": 2, "hapus": 2}[e.Isi]
	if len(e.Arg) != butuh {
		return fmt.Errorf("baris %d: %q butuh %d nilai", e.Baris, e.Isi, butuh)
	}
	for _, a := range e.Arg {
		if err := v.periksa(a); err != nil {
			return err
		}
	}
	d := e.Arg[0].Tipe
	if !adalahDaftar(d) && !(e.Isi == "panjang" && d == "teks") {
		return fmt.Errorf("baris %d: %q hanya untuk daftar", e.Baris, e.Isi)
	}
	e.Nomor, e.Tipe = -1, "angka"
	if e.Isi == "hapus" {
		e.Tipe = ""
		if e.Arg[1].Tipe != "angka" {
			return fmt.Errorf("baris %d: bentuknya hapus(daftar, nomor)", e.Baris)
		}
	}
	if e.Isi == "tambahkan" {
		e.Tipe = ""
		if !muat(strings.TrimPrefix(d, "daftar "), e.Arg[1].Tipe) {
			return fmt.Errorf("baris %d: %s tidak bisa diisi %s", e.Baris, d, e.Arg[1].Tipe)
		}
	}
	return nil
}
