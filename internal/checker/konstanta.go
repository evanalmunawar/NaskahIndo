package checker

import (
	"fmt"

	"naskahindo/internal/parser"
)

// daftarKonstanta memeriksa "NAMA = nilai" di luar fungsi. Nilainya harus
// ditulis langsung, karena setiap pemakaian diganti dengan nilai itu.
func (v *pemeriksa) daftarKonstanta(p *parser.Program) error {
	v.konstanta = map[string]*parser.Ekspresi{}
	for _, k := range p.Konstanta {
		salah := func(format string, a ...any) error {
			err := fmt.Errorf("baris %d: "+format, append([]any{k.Baris}, a...)...)
			if k.Berkas != "" {
				return fmt.Errorf("%s: %w", k.Berkas, err)
			}
			return err
		}
		_, fungsi := v.fungsi[k.Nama]
		if v.konstanta[k.Nama] != nil || fungsi || v.luar[k.Nama] != nil || bawaan[k.Nama] != nil || v.struktur[k.Nama] != nil {
			return salah("nama %q sudah dipakai", k.Nama)
		}
		x := k.Nilai
		if x.Op == "negatif" && (x.Kiri.Op == "angka" || x.Kiri.Op == "desimal") {
			x = x.Kiri
		}
		if x.Op != "angka" && x.Op != "desimal" && x.Op != "teks" && x.Op != "logika" {
			return salah("konstanta %q harus berupa angka, desimal, teks, benar, atau salah", k.Nama)
		}
		if err := v.periksa(k.Nilai); err != nil {
			return err
		}
		v.konstanta[k.Nama] = k.Nilai
	}
	return nil
}

// bolehJadiNama menolak variabel yang namanya sama dengan konstanta.
func (v *pemeriksa) bolehJadiNama(nama string, baris int) error {
	if v.konstanta[nama] != nil {
		return fmt.Errorf("baris %d: %q adalah konstanta, tidak bisa diubah atau dipakai sebagai nama variabel", baris, nama)
	}
	return nil
}
