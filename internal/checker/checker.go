package checker

import (
	"fmt"
	"maps"
	"strconv"
	"strings"

	"naskahindo/internal/parser"
)

type variabel struct {
	nomor int
	tipe  string
}

type pemeriksa struct {
	program  *parser.Program
	struktur map[string]*parser.Struktur
	nama     map[string]variabel
	jumlah   int // banyak variabel di seluruh program
	fungsi   map[string]int
	luar     map[string]*parser.Fungsi // fungsi dari pustaka C
	daftar   []*parser.Fungsi

	konstanta map[string]*parser.Ekspresi
	kini      *parser.Fungsi // fungsi yang sedang diperiksa
}

// Periksa menentukan tipe setiap ekspresi, variabel, dan fungsi.
func Periksa(p *parser.Program) error {
	v := &pemeriksa{program: p, fungsi: map[string]int{}, daftar: p.Fungsi}
	if err := v.daftarStruktur(p); err != nil {
		return err
	}
	for i, f := range p.Fungsi {
		if v.struktur[f.Nama] != nil {
			return fmt.Errorf("baris %d: nama %q sudah dipakai struktur", f.Baris, f.Nama)
		}
		if err := v.cekTipe(f.Hasil, f.Baris); err != nil {
			return err
		}
		if _, ada := v.fungsi[f.Nama]; ada {
			return fmt.Errorf("baris %d: fungsi %q sudah ada", f.Baris, f.Nama)
		}
		if bawaan[f.Nama] != nil {
			return fmt.Errorf("baris %d: %q sudah dipakai fungsi bawaan", f.Baris, f.Nama)
		}
		v.fungsi[f.Nama] = i
	}
	if err := v.daftarPustaka(p); err != nil {
		return err
	}
	if err := v.daftarKonstanta(p); err != nil {
		return err
	}
	for _, f := range p.Fungsi {
		if err := cekPerulangan(f.Isi, false); err != nil {
			if f.Berkas != "" {
				return fmt.Errorf("%s: %w", f.Berkas, err)
			}
			return err
		}
	}
	i, ada := v.fungsi["utama"]
	if !ada || len(p.Fungsi[i].Param) > 0 || p.Fungsi[i].Hasil != "" {
		return fmt.Errorf("program harus punya 'fungsi utama():' tanpa parameter dan hasil")
	}
	for _, f := range p.Fungsi {
		v.kini, v.nama = f, map[string]variabel{}
		for _, a := range f.Param {
			if err := v.cekTipe(a.Tipe, f.Baris); err != nil {
				return err
			}
			if _, ada := v.nama[a.Nama]; ada {
				return fmt.Errorf("baris %d: parameter %q ditulis dua kali", f.Baris, a.Nama)
			}
			if err := v.bolehJadiNama(a.Nama, f.Baris); err != nil {
				return err
			}
			a.Nomor = v.jumlah
			v.jumlah++
			v.nama[a.Nama] = variabel{a.Nomor, a.Tipe}
		}
		if err := v.blok(f.Isi); err != nil {
			if f.Berkas != "" {
				return fmt.Errorf("%s: %w", f.Berkas, err)
			}
			return err
		}
		if f.Hasil != "" && !pastiHasil(f.Isi) {
			return fmt.Errorf("baris %d: fungsi %q tidak selalu mengembalikan 'hasil'", f.Baris, f.Nama)
		}
	}
	return nil
}

// pastiHasil benar bila semua jalur di blok berakhir dengan 'hasil'.
func pastiHasil(daftar []*parser.Perintah) bool {
	for _, c := range daftar {
		if c.Jenis == "hasil" || c.Jenis == "jika" && pastiHasil(c.Maka) && pastiHasil(c.Lain) ||
			c.Jenis == "sementara" && pastiHasil(c.Maka) || c.Jenis == "panggil" && c.Nilai.Isi == "keluar" {
			return true
		}
	}
	return false
}

func muat(wadah, isi string) bool {
	return wadah == isi || wadah == "desimal" && isi == "angka" || isi == "kosong" && bisaKosong(wadah)
}

// bisaKosong benar untuk struktur dan penunjuk, yang boleh diisi 'kosong'.
func bisaKosong(t string) bool {
	return t != "" && t != "kosong" && !dasar(t) && !adalahDaftar(t) && !adalahKamus(t)
}

// cekPerulangan memastikan 'berhenti' dan 'lewati' hanya ada di dalam perulangan.
func cekPerulangan(daftar []*parser.Perintah, dalam bool) error {
	for _, c := range daftar {
		if (c.Jenis == "berhenti" || c.Jenis == "lewati") && !dalam {
			return fmt.Errorf("baris %d: '%s' hanya bisa dipakai di dalam perulangan", c.Nilai.Baris, c.Jenis)
		}
		ulang := dalam || c.Jenis == "selama" || c.Jenis == "ulangi" || c.Jenis == "ulangi_dalam"
		if err := cekPerulangan(c.Maka, ulang); err != nil {
			return err
		}
		if err := cekPerulangan(c.Lain, dalam); err != nil {
			return err
		}
	}
	return nil
}

// panggil memeriksa nama fungsi dan nilai yang dikirim.
func (v *pemeriksa) panggil(e *parser.Ekspresi) error {
	if e.Isi == "bebaskan" {
		return fmt.Errorf("baris %d: 'bebaskan' tidak menghasilkan nilai", e.Baris)
	}
	if s := v.struktur[e.Isi]; s != nil {
		return v.buatStruktur(e, s)
	}
	if e.Isi == "teks" {
		return v.jadiTeks(e)
	}
	if e.Isi == "panjang" || e.Isi == "tambahkan" || e.Isi == "hapus" || e.Isi == "ada" || e.Isi == "kunci" {
		return v.bawaanDaftar(e)
	}
	if grafis[e.Isi] {
		v.program.Grafis = true
	}
	f, i := bawaan[e.Isi], -1
	if x := v.luar[e.Isi]; x != nil {
		f, i = x, -2 // -2 menandai fungsi C
	}
	if f == nil {
		n, ada := v.fungsi[e.Isi]
		if !ada {
			return fmt.Errorf("baris %d: fungsi %q belum dibuat", e.Baris, e.Isi)
		}
		f, i = v.daftar[n], n
	}
	if len(e.Arg) != len(f.Param) {
		return fmt.Errorf("baris %d: fungsi %q butuh %d nilai, diberi %d", e.Baris, f.Nama, len(f.Param), len(e.Arg))
	}
	for n, a := range e.Arg {
		if err := v.periksa(a); err != nil {
			return err
		}
		if p := f.Param[n]; !muat(p.Tipe, a.Tipe) {
			return fmt.Errorf("baris %d: parameter %q bertipe %s, diberi %s", e.Baris, p.Nama, p.Tipe, a.Tipe)
		}
	}
	e.Nomor, e.Tipe = i, f.Hasil
	return nil
}

// blok memeriksa perintah. Variabel yang dibuat di dalamnya hilang saat blok selesai.
func (v *pemeriksa) blok(daftar []*parser.Perintah) error {
	luar := maps.Clone(v.nama)
	defer func() { v.nama = luar }()

	for _, c := range daftar {
		if c.Jenis == "berhenti" || c.Jenis == "lewati" {
			continue // tempatnya sudah diperiksa cekPerulangan
		}
		if c.Jenis == "sementara" {
			if err := v.blok(c.Maka); err != nil {
				return err
			}
			continue
		}
		if c.Jenis == "isi_bagian" {
			if err := v.periksa(c.Target); err != nil {
				return err
			}
			if c.Target.Op == "indeks" && c.Target.Kiri.Tipe == "teks" {
				return fmt.Errorf("baris %d: huruf di dalam teks tidak bisa diganti, buat teks baru", c.Nilai.Baris)
			}
			if err := v.periksa(c.Nilai); err != nil {
				return err
			}
			if !muat(c.Target.Tipe, c.Nilai.Tipe) {
				return fmt.Errorf("baris %d: isinya harus %s, bukan %s", c.Nilai.Baris, c.Target.Tipe, c.Nilai.Tipe)
			}
			continue
		}
		if c.Jenis == "panggil" && c.Nilai.Isi == "bebaskan" {
			if err := v.bebaskan(c.Nilai); err != nil {
				return err
			}
			continue
		}
		if c.Jenis == "panggil" {
			if err := v.panggil(c.Nilai); err != nil {
				return err
			}
			continue
		}
		if err := v.periksa(c.Nilai); err != nil {
			return err
		}
		if t := c.Nilai.Tipe; c.Jenis == "tampilkan" && !dasar(dasarDaftar(t)) {
			return fmt.Errorf("baris %d: %s tidak bisa ditampilkan langsung, tampilkan isinya satu per satu", c.Nilai.Baris, t)
		}
		switch c.Jenis {
		case "hasil":
			if v.kini.Hasil == "" {
				return fmt.Errorf("baris %d: fungsi %q tidak punya tipe hasil (tambahkan '-> tipe')", c.Nilai.Baris, v.kini.Nama)
			}
			if !muat(v.kini.Hasil, c.Nilai.Tipe) {
				return fmt.Errorf("baris %d: hasil harus %s, bukan %s", c.Nilai.Baris, v.kini.Hasil, c.Nilai.Tipe)
			}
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
			if c.Langkah != nil {
				if err := v.periksa(c.Langkah); err != nil {
					return err
				}
				if c.Langkah.Tipe != "angka" {
					return fmt.Errorf("baris %d: 'langkah' harus angka bulat", c.Nilai.Baris)
				}
			}
			if _, ada := v.nama[c.Nama]; ada {
				return fmt.Errorf("baris %d: nama %q sudah dipakai variabel lain", c.Nilai.Baris, c.Nama)
			}
			if err := v.bolehJadiNama(c.Nama, c.Nilai.Baris); err != nil {
				return err
			}
			c.Nomor = v.jumlah
			v.jumlah++
			v.nama[c.Nama] = variabel{c.Nomor, "angka"}
			err := v.blok(c.Maka)
			delete(v.nama, c.Nama)
			if err != nil {
				return err
			}
		case "ulangi_dalam":
			isi := ""
			switch t := c.Nilai.Tipe; {
			case t == "teks":
				isi = "teks" // per huruf
			case adalahDaftar(t):
				isi = strings.TrimPrefix(t, "daftar ")
			case adalahKamus(t):
				isi, _ = bagianKamus(t) // kamus diulang per kunci
			default:
				return fmt.Errorf("baris %d: 'ulangi ... dalam' hanya untuk daftar, kamus, dan teks", c.Nilai.Baris)
			}
			if _, ada := v.nama[c.Nama]; ada {
				return fmt.Errorf("baris %d: nama %q sudah dipakai variabel lain", c.Nilai.Baris, c.Nama)
			}
			if err := v.bolehJadiNama(c.Nama, c.Nilai.Baris); err != nil {
				return err
			}
			c.Nomor = v.jumlah
			v.jumlah++
			v.nama[c.Nama] = variabel{c.Nomor, isi}
			err := v.blok(c.Maka)
			delete(v.nama, c.Nama)
			if err != nil {
				return err
			}
		case "isi":
			if err := v.bolehJadiNama(c.Nama, c.Nilai.Baris); err != nil {
				return err
			}
			lama, ada := v.nama[c.Nama]
			if !ada {
				if c.Nilai.Tipe == "kosong" {
					return fmt.Errorf("baris %d: variabel baru %q tidak bisa langsung diisi 'kosong' karena tipenya belum diketahui", c.Nilai.Baris, c.Nama)
				}
				lama = variabel{v.jumlah, c.Nilai.Tipe}
				v.jumlah++
				v.nama[c.Nama] = lama
				c.Baru = true
			} else if !muat(lama.tipe, c.Nilai.Tipe) {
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
	case "nihil":
		e.Tipe = "kosong"
	case "daftar":
		return v.literal(e)
	case "indeks":
		return v.indeks(e)
	case "anggota":
		return v.anggota(e)
	case "kosong", "kamus_baru":
		return v.cekTipe(e.Tipe, e.Baris)
	case "panggil":
		if err := v.panggil(e); err != nil {
			return err
		}
		if e.Tipe == "" {
			return salah(fmt.Sprintf("fungsi %q tidak mengembalikan nilai", e.Isi))
		}
	case "var":
		x, ada := v.nama[e.Isi]
		if k := v.konstanta[e.Isi]; k != nil && !ada {
			baris := e.Baris
			*e = *k // pemakaian konstanta sama dengan menulis nilainya
			e.Baris = baris
			return nil
		}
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
		if e.Op == "+" && a == "teks" && b == "teks" {
			e.Tipe = "teks"
			return nil
		}
		keduanyaBilangan := bilangan(a) && bilangan(b)
		var cocok bool
		switch e.Op {
		case "panggil":
			if err := v.panggil(e); err != nil {
				return err
			}
			if e.Tipe == "" {
				return salah(fmt.Sprintf("fungsi %q tidak mengembalikan nilai", e.Isi))
			}
		case "dan", "atau":
			cocok = a == "logika" && b == "logika"
		case "==", "!=":
			cocok = keduanyaBilangan || a == b && (dasar(a) || a == "penunjuk") ||
				a == "kosong" && bisaKosong(b) || b == "kosong" && bisaKosong(a)
		case "<", ">", "<=", ">=":
			cocok = keduanyaBilangan || a == "tanggal" && b == "tanggal"
		default:
			cocok = keduanyaBilangan
		}
		if !cocok {
			return salah(fmt.Sprintf("operasi %q tidak bisa dipakai pada %s dan %s", e.Op, a, b))
		}
		switch e.Op {
		case "panggil":
			if err := v.panggil(e); err != nil {
				return err
			}
			if e.Tipe == "" {
				return salah(fmt.Sprintf("fungsi %q tidak mengembalikan nilai", e.Isi))
			}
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

// jadiTeks memeriksa teks(x).
func (v *pemeriksa) jadiTeks(e *parser.Ekspresi) error {
	if len(e.Arg) != 1 {
		return fmt.Errorf("baris %d: 'teks' butuh 1 nilai", e.Baris)
	}
	if err := v.periksa(e.Arg[0]); err != nil {
		return err
	}
	if !dasar(e.Arg[0].Tipe) {
		return fmt.Errorf("baris %d: %s tidak bisa diubah jadi teks", e.Baris, e.Arg[0].Tipe)
	}
	e.Nomor, e.Tipe = -1, "teks"
	return nil
}
