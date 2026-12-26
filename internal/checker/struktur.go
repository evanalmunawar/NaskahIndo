package checker

import (
	"fmt"
	"strings"

	"naskahindo/internal/parser"
)

func dasar(t string) bool {
	return t == "angka" || t == "desimal" || t == "teks" || t == "logika" || t == "tanggal"
}

// cekTipe memastikan nama tipe dikenal.
func (v *pemeriksa) cekTipe(t string, baris int) error {
	if adalahKamus(t) {
		return v.cekKamus(t, baris)
	}
	isi := strings.TrimPrefix(t, "daftar ")
	if t == "" || dasar(isi) || isi == "penunjuk" || v.struktur[isi] != nil {
		return nil
	}
	return fmt.Errorf("baris %d: tipe %q tidak dikenal", baris, isi)
}

func (v *pemeriksa) daftarStruktur(p *parser.Program) error {
	v.struktur = map[string]*parser.Struktur{}
	for _, s := range p.Struktur {
		if dasar(s.Nama) || s.Nama == "penunjuk" || bawaan[s.Nama] != nil || v.struktur[s.Nama] != nil {
			return fmt.Errorf("baris %d: nama %q sudah dipakai", s.Baris, s.Nama)
		}
		v.struktur[s.Nama] = s
	}
	for _, s := range p.Struktur {
		ada := map[string]bool{}
		for _, a := range s.Isi {
			if ada[a.Nama] {
				return fmt.Errorf("baris %d: %q ditulis dua kali", s.Baris, a.Nama)
			}
			ada[a.Nama] = true
			if err := v.cekTipe(a.Tipe, s.Baris); err != nil {
				return err
			}
		}
	}
	return nil
}

// buatStruktur memeriksa Pemain("Budi", 80).
func (v *pemeriksa) buatStruktur(e *parser.Ekspresi, s *parser.Struktur) error {
	if len(e.Arg) != len(s.Isi) {
		return fmt.Errorf("baris %d: %q butuh %d nilai, diberi %d", e.Baris, s.Nama, len(s.Isi), len(e.Arg))
	}
	for i, a := range e.Arg {
		if err := v.periksa(a); err != nil {
			return err
		}
		if x := s.Isi[i]; !muat(x.Tipe, a.Tipe) {
			return fmt.Errorf("baris %d: %q bertipe %s, diberi %s", e.Baris, x.Nama, x.Tipe, a.Tipe)
		}
	}
	e.Op, e.Tipe = "buat", s.Nama
	return nil
}

// anggota memeriksa p.nama.
func (v *pemeriksa) anggota(e *parser.Ekspresi) error {
	if err := v.periksa(e.Kiri); err != nil {
		return err
	}
	if s := v.struktur[e.Kiri.Tipe]; s != nil {
		for _, a := range s.Isi {
			if a.Nama == e.Isi {
				e.Tipe = a.Tipe
				return nil
			}
		}
	}
	return fmt.Errorf("baris %d: %s tidak punya %q", e.Baris, e.Kiri.Tipe, e.Isi)
}
