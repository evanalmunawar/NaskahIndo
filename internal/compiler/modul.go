package compiler

import (
	"fmt"
	"os"
	"path/filepath"

	"naskahindo/internal/lexer"
	"naskahindo/internal/parser"
)

func urai(sumber string) (*parser.Program, error) {
	token, err := lexer.Pindai(sumber)
	if err != nil {
		return nil, denganKode(err, sumber)
	}
	program, err := parser.Urai(token)
	if err != nil {
		return nil, denganKode(err, sumber)
	}
	return program, nil
}

// gabungModul memuat semua modul yang dipakai, masing-masing satu kali.
// Modul dicari di folder file utama.
func gabungModul(utama *parser.Program, folder, berkasUtama string, sumberModul map[string]string) error {
	sudah := map[string]bool{berkasUtama: true}
	antre := utama.Pakai
	for len(antre) > 0 {
		nama := antre[0] + ".nsk"
		antre = antre[1:]
		if sudah[nama] {
			continue
		}
		sudah[nama] = true
		sumber, err := os.ReadFile(filepath.Join(folder, nama))
		if err != nil {
			return fmt.Errorf("modul %q tidak bisa dibuka: %w", nama, err)
		}
		sumberModul[nama] = string(sumber)
		m, err := urai(string(sumber))
		if err != nil {
			return fmt.Errorf("%s: %w", nama, err)
		}
		for _, f := range m.Fungsi {
			if f.Nama == "utama" {
				return fmt.Errorf("%s: modul tidak boleh punya fungsi utama", nama)
			}
			f.Berkas = nama
		}
		for _, l := range m.Pustaka {
			l.Berkas = nama
		}
		for _, k := range m.Konstanta {
			k.Berkas = nama
		}
		utama.Konstanta = append(utama.Konstanta, m.Konstanta...)
		utama.Pustaka = append(utama.Pustaka, m.Pustaka...)
		utama.Fungsi = append(utama.Fungsi, m.Fungsi...)
		utama.Struktur = append(utama.Struktur, m.Struktur...)
		antre = append(antre, m.Pakai...)
	}
	return nil
}
