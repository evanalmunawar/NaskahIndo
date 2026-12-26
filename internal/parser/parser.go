package parser

import (
	"fmt"

	"naskahindo/internal/lexer"
)

// Ekspresi adalah simpul AST yang menghasilkan nilai.
type Ekspresi struct {
	Op    string // "var", "angka", "desimal", "teks", "negatif", "+", "-", "*", "/", "%"
	Isi   string
	Kiri  *Ekspresi
	Kanan *Ekspresi
	Arg   []*Ekspresi // nilai untuk "panggil"
	Baris int
	Tipe  string // diisi oleh checker
	Nomor int    // nomor variabel, diisi oleh checker
}

// Perintah adalah "tampilkan nilai", "Nama = nilai", atau "jika".
type Perintah struct {
	Tunda   bool      // dijalankan saat blok selesai
	Target  *Ekspresi // untuk "isi_bagian"
	Jenis   string    // "tampilkan", "isi", "jika", "selama", "ulangi", "panggil", "hasil", "isi_bagian"
	Nama    string
	Nilai   *Ekspresi   // untuk "jika": syaratnya
	Maka    []*Perintah // isi blok "jika", "selama", atau "ulangi"
	Sampai  *Ekspresi   // batas akhir "ulangi" (Nilai adalah batas awal)
	Langkah *Ekspresi   // lompatan "ulangi", nil berarti maju satu
	Lain    []*Perintah
	Nomor   int  // nomor variabel, diisi oleh checker
	Baru    bool // variabel pertama kali dibuat, diisi oleh checker
}

// Param adalah satu parameter fungsi.
type Param struct {
	Nama, Tipe string
	Nomor      int // diisi oleh checker
}

// Fungsi adalah satu definisi fungsi.
type Fungsi struct {
	Berkas string // nama file modul, kosong untuk file utama
	Nama   string
	Param  []*Param
	Hasil  string // kosong bila tidak mengembalikan nilai
	Isi    []*Perintah
	Baris  int
}

// Pustaka adalah daftar fungsi C dari satu file header.
type Pustaka struct {
	Berkas string // nama file modul, kosong untuk file utama
	Header string
	Tautan string // nama untuk -l, boleh kosong
	Fungsi []*Fungsi
	Baris  int
}

// Struktur adalah definisi data bentukan.
type Struktur struct {
	Nama  string
	Isi   []*Param
	Baris int
}

// Konstanta adalah "NAMA = nilai" di luar fungsi.
type Konstanta struct {
	Berkas string // nama file modul, kosong untuk file utama
	Nama   string
	Nilai  *Ekspresi
	Baris  int
}

// Program adalah daftar semua fungsi.
type Program struct {
	Grafis   bool     // memakai fungsi grafis, diisi oleh checker
	Pakai    []string // nama modul
	Struktur []*Struktur
	Fungsi   []*Fungsi
	Pustaka  []*Pustaka

	Konstanta []*Konstanta
}

type parser struct {
	token []lexer.Token
	pos   int
}

func (p *parser) lihat() lexer.Token { return p.token[p.pos] }

func (p *parser) maju() lexer.Token {
	t := p.token[p.pos]
	if t.Jenis != lexer.Akhir {
		p.pos++
	}
	return t
}

func (p *parser) adalah(isi string) bool {
	t := p.lihat()
	return (t.Jenis == lexer.Simbol || t.Jenis == lexer.Kunci) && t.Isi == isi
}

func (p *parser) salah(pesan string) error {
	t := p.lihat()
	return &lexer.Galat{Baris: t.Baris, Kolom: t.Kolom, Pesan: pesan}
}

// Urai menyusun token menjadi Program.
func Urai(token []lexer.Token) (*Program, error) {
	p := &parser{token: token}
	prog := &Program{}
	for p.lihat().Jenis != lexer.Akhir {
		if p.adalah("pakai") {
			p.maju()
			nama := p.maju()
			if nama.Jenis != lexer.Nama || p.maju().Jenis != lexer.BarisBaru {
				return nil, fmt.Errorf("baris %d: bentuknya 'pakai namamodul'", nama.Baris)
			}
			prog.Pakai = append(prog.Pakai, nama.Isi)
			continue
		}
		if p.adalah("pustaka") {
			l, err := p.pustaka()
			if err != nil {
				return nil, err
			}
			prog.Pustaka = append(prog.Pustaka, l)
			continue
		}
		if p.adalah("struktur") {
			s, err := p.struktur()
			if err != nil {
				return nil, err
			}
			prog.Struktur = append(prog.Struktur, s)
			continue
		}
		if p.lihat().Jenis == lexer.Nama && p.token[p.pos+1].Isi == "=" {
			nama := p.maju()
			p.maju()
			nilai, err := p.ekspresi()
			if err != nil {
				return nil, err
			}
			if p.maju().Jenis != lexer.BarisBaru {
				return nil, fmt.Errorf("baris %d: ada sisa tulisan setelah nilai konstanta", nama.Baris)
			}
			prog.Konstanta = append(prog.Konstanta, &Konstanta{Nama: nama.Isi, Nilai: nilai, Baris: nama.Baris})
			continue
		}
		f, err := p.fungsi()
		if err != nil {
			return nil, err
		}
		prog.Fungsi = append(prog.Fungsi, f)
	}
	return prog, nil
}

func (p *parser) fungsi() (*Fungsi, error) {
	f, err := p.kepala()
	if err != nil {
		return nil, err
	}
	f.Isi, err = p.blok()
	return f, err
}

// kepala membaca "fungsi nama(...) -> tipe" tanpa isinya.
func (p *parser) kepala() (*Fungsi, error) {
	if !p.adalah("fungsi") {
		return nil, p.salah("di luar fungsi hanya boleh ada definisi 'fungsi'")
	}
	p.maju()
	nama := p.maju()
	if nama.Jenis != lexer.Nama || !p.adalah("(") {
		return nil, p.salah("bentuknya 'fungsi nama(a: angka) -> angka:'")
	}
	p.maju()
	f := &Fungsi{Nama: nama.Isi, Baris: nama.Baris}
	for !p.adalah(")") {
		n := p.maju()
		if n.Jenis != lexer.Nama || !p.adalah(":") {
			return nil, p.salah("parameter ditulis 'nama: tipe'")
		}
		p.maju()
		tipe, err := p.tipe()
		if err != nil {
			return nil, err
		}
		f.Param = append(f.Param, &Param{Nama: n.Isi, Tipe: tipe})
		if p.adalah(",") {
			p.maju()
		} else if !p.adalah(")") {
			return nil, p.salah("pisahkan parameter dengan koma")
		}
	}
	p.maju()
	var err error
	if p.adalah("->") {
		p.maju()
		if f.Hasil, err = p.tipe(); err != nil {
			return nil, err
		}
	}
	return f, nil
}

// pustaka membaca: pustaka "header.h" [tautkan "nama"]: lalu deklarasi fungsi.
func (p *parser) pustaka() (*Pustaka, error) {
	bentuk := `bentuknya pustaka "math.h": atau pustaka "zlib.h" tautkan "z":`
	l := &Pustaka{Baris: p.maju().Baris}
	if p.lihat().Jenis != lexer.Teks {
		return nil, p.salah(bentuk)
	}
	l.Header = p.maju().Isi
	if p.adalah("tautkan") {
		p.maju()
		if p.lihat().Jenis != lexer.Teks || p.lihat().Isi == "" {
			return nil, p.salah(bentuk)
		}
		l.Tautan = p.maju().Isi
	}
	if !p.adalah(":") {
		return nil, p.salah("diharapkan ':'")
	}
	p.maju()
	if p.maju().Jenis != lexer.BarisBaru || p.maju().Jenis != lexer.Masuk {
		return nil, p.salah("isi pustaka harus menjorok ke dalam")
	}
	for p.lihat().Jenis != lexer.Keluar {
		f, err := p.kepala()
		if err != nil {
			return nil, err
		}
		if p.maju().Jenis != lexer.BarisBaru {
			return nil, p.salah("fungsi pustaka ditulis satu baris, tanpa isi")
		}
		l.Fungsi = append(l.Fungsi, f)
	}
	p.maju()
	return l, nil
}

// isiKamus membaca "teks, angka)" sesudah "kamus(" dan memberi tipe "kamus teks angka".
func (p *parser) isiKamus() (string, error) {
	bentuk := "bentuknya kamus(teks, angka)"
	k, err := p.tipe()
	if err != nil {
		return "", err
	}
	if !p.adalah(",") {
		return "", p.salah(bentuk)
	}
	p.maju()
	n, err := p.tipe()
	if err != nil {
		return "", err
	}
	if !p.adalah(")") {
		return "", p.salah(bentuk)
	}
	p.maju()
	return "kamus " + k + " " + n, nil
}

func (p *parser) tipe() (string, error) {
	if p.lihat().Isi == "kamus" {
		p.maju()
		if !p.adalah("(") {
			return "", p.salah("bentuknya kamus(teks, angka)")
		}
		p.maju()
		return p.isiKamus()
	}
	awal := ""
	for p.lihat().Isi == "daftar" {
		p.maju()
		awal += "daftar "
	}
	if t := p.lihat(); t.Jenis != lexer.Nama || t.Isi == "daftar" || t.Isi == "kamus" {
		return "", p.salah("diharapkan nama tipe")
	}
	return awal + p.maju().Isi, nil
}

func (p *parser) struktur() (*Struktur, error) {
	p.maju()
	nama := p.maju()
	if nama.Jenis != lexer.Nama || !p.adalah(":") {
		return nil, p.salah("bentuknya 'struktur Nama:'")
	}
	p.maju()
	if p.maju().Jenis != lexer.BarisBaru || p.maju().Jenis != lexer.Masuk {
		return nil, p.salah("isi struktur harus menjorok ke dalam")
	}
	s := &Struktur{Nama: nama.Isi, Baris: nama.Baris}
	for p.lihat().Jenis != lexer.Keluar {
		n := p.maju()
		if n.Jenis != lexer.Nama || !p.adalah(":") {
			return nil, p.salah("isi struktur ditulis 'nama: tipe'")
		}
		p.maju()
		tipe, err := p.tipe()
		if err != nil {
			return nil, err
		}
		if p.maju().Jenis != lexer.BarisBaru {
			return nil, p.salah("satu isi per baris")
		}
		s.Isi = append(s.Isi, &Param{Nama: n.Isi, Tipe: tipe})
	}
	p.maju()
	return s, nil
}

// blok membaca ":" lalu perintah-perintah yang menjorok.
func (p *parser) blok() ([]*Perintah, error) {
	if !p.adalah(":") {
		return nil, p.salah("diharapkan ':'")
	}
	p.maju()
	if p.maju().Jenis != lexer.BarisBaru || p.maju().Jenis != lexer.Masuk {
		return nil, p.salah("isi blok harus di baris baru dan menjorok ke dalam")
	}
	var daftar []*Perintah
	for p.lihat().Jenis != lexer.Keluar {
		c, err := p.perintah()
		if err != nil {
			return nil, err
		}
		daftar = append(daftar, c)
	}
	p.maju()
	return daftar, nil
}

func (p *parser) perintah() (*Perintah, error) {
	if p.adalah("tunda") {
		t := p.maju()
		c, err := p.perintah()
		if err != nil {
			return nil, err
		}
		if c.Jenis != "panggil" || c.Nilai.Isi != "bebaskan" || c.Tunda {
			return nil, fmt.Errorf("baris %d: untuk sekarang hanya 'tunda bebaskan(x)'", t.Baris)
		}
		c.Tunda = true
		return c, nil
	}
	if p.adalah("berhenti") || p.adalah("lewati") {
		c := &Perintah{Jenis: p.lihat().Isi, Nilai: &Ekspresi{Baris: p.maju().Baris}}
		if p.maju().Jenis != lexer.BarisBaru {
			return nil, p.salah(c.Jenis + " ditulis sendirian dalam satu baris")
		}
		return c, nil
	}
	if p.adalah("sementara") {
		p.maju()
		isi, err := p.blok()
		if err != nil {
			return nil, err
		}
		return &Perintah{Jenis: "sementara", Maka: isi}, nil
	}
	if p.adalah("jika") {
		p.maju()
		return p.jika()
	}
	if p.adalah("selama") {
		p.maju()
		syarat, err := p.ekspresi()
		if err != nil {
			return nil, err
		}
		isi, err := p.blok()
		if err != nil {
			return nil, err
		}
		return &Perintah{Jenis: "selama", Nilai: syarat, Maka: isi}, nil
	}
	if p.adalah("ulangi") {
		p.maju()
		return p.ulangi()
	}
	if t := p.lihat(); t.Jenis == lexer.Nama && p.token[p.pos+1].Isi == "(" {
		e, err := p.tunggal()
		if err != nil {
			return nil, err
		}
		if p.maju().Jenis != lexer.BarisBaru {
			return nil, fmt.Errorf("baris %d: ada sisa tulisan setelah pemanggilan fungsi", t.Baris)
		}
		return &Perintah{Jenis: "panggil", Nilai: e}, nil
	}
	if t := p.lihat(); t.Jenis == lexer.Nama && (p.token[p.pos+1].Isi == "[" || p.token[p.pos+1].Isi == ".") {
		target, err := p.tunggal()
		if err != nil {
			return nil, err
		}
		op, gabung := p.gabungan()
		if !gabung && !p.adalah("=") {
			return nil, p.salah("diharapkan '='")
		}
		// Sasaran dibaca dua kali, jadi pemanggilan fungsi di dalamnya akan berjalan dua kali.
		if gabung && adaPanggilan(target) {
			return nil, p.salah("simpan hasil fungsi ke variabel dulu sebelum memakai '" + op + "='")
		}
		baris := p.maju().Baris
		nilai, err := p.ekspresi()
		if err != nil {
			return nil, err
		}
		if gabung {
			nilai = &Ekspresi{Op: op, Kiri: target, Kanan: nilai, Baris: baris}
		}
		if p.maju().Jenis != lexer.BarisBaru {
			return nil, fmt.Errorf("baris %d: ada sisa tulisan setelah ekspresi", t.Baris)
		}
		return &Perintah{Jenis: "isi_bagian", Target: target, Nilai: nilai}, nil
	}
	c := &Perintah{}
	var gabung *Ekspresi // sisi kiri untuk 'x += nilai'
	switch t := p.maju(); {
	case t.Jenis == lexer.Kunci && t.Isi == "tampilkan":
		c.Jenis = "tampilkan"
	case t.Jenis == lexer.Kunci && t.Isi == "hasil":
		c.Jenis = "hasil"
	case t.Jenis == lexer.Nama && p.adalah("="):
		p.maju()
		c.Jenis, c.Nama = "isi", t.Isi
	case t.Jenis == lexer.Nama && adaGabungan(p):
		op, _ := p.gabungan()
		c.Jenis, c.Nama = "isi", t.Isi
		gabung = &Ekspresi{Op: op, Kiri: &Ekspresi{Op: "var", Isi: t.Isi, Baris: t.Baris}, Baris: p.maju().Baris}
	default:
		return nil, &lexer.Galat{Baris: t.Baris, Kolom: t.Kolom, Pesan: fmt.Sprintf("perintah tidak dikenal di dekat %q", t.Isi)}
	}
	e, err := p.ekspresi()
	if err != nil {
		return nil, err
	}
	if p.maju().Jenis != lexer.BarisBaru {
		return nil, fmt.Errorf("baris %d: ada sisa tulisan setelah ekspresi", e.Baris)
	}
	if gabung != nil {
		gabung.Kanan, e = e, gabung
	}
	c.Nilai = e
	return c, nil
}

// gabungan mengenali '+=', '-=', '*=', '/=', '%=' dan memberi operatornya.
func (p *parser) gabungan() (string, bool) {
	for _, op := range []string{"+", "-", "*", "/", "%"} {
		if p.adalah(op + "=") {
			return op, true
		}
	}
	return "", false
}

func adaGabungan(p *parser) bool {
	_, ada := p.gabungan()
	return ada
}

func adaPanggilan(e *Ekspresi) bool {
	return e != nil && (e.Op == "panggil" || adaPanggilan(e.Kiri) || adaPanggilan(e.Kanan))
}

// ulangi membaca "i dari a sampai b:" atau "x dalam d:" beserta bloknya.
func (p *parser) ulangi() (*Perintah, error) {
	bentuk := "bentuknya 'ulangi i dari 1 sampai 5:'"
	nama := p.maju()
	// 'dalam' hanya istimewa di sini, jadi tetap boleh dipakai sebagai nama.
	if nama.Jenis == lexer.Nama && p.lihat().Isi == "dalam" {
		p.maju()
		c := &Perintah{Jenis: "ulangi_dalam", Nama: nama.Isi}
		var err error
		if c.Nilai, err = p.ekspresi(); err != nil {
			return nil, err
		}
		if c.Maka, err = p.blok(); err != nil {
			return nil, err
		}
		return c, nil
	}
	if nama.Jenis != lexer.Nama || !p.adalah("dari") {
		return nil, p.salah(bentuk)
	}
	p.maju()
	c := &Perintah{Jenis: "ulangi", Nama: nama.Isi}
	var err error
	if c.Nilai, err = p.ekspresi(); err != nil {
		return nil, err
	}
	if !p.adalah("sampai") {
		return nil, p.salah(bentuk)
	}
	p.maju()
	if c.Sampai, err = p.ekspresi(); err != nil {
		return nil, err
	}
	// 'langkah' hanya istimewa di sini, jadi tetap boleh dipakai sebagai nama.
	if p.lihat().Isi == "langkah" {
		p.maju()
		if c.Langkah, err = p.ekspresi(); err != nil {
			return nil, err
		}
	}
	if c.Maka, err = p.blok(); err != nil {
		return nil, err
	}
	return c, nil
}

// jika membaca syarat, blok, lalu "atau jika" atau "lainnya" bila ada.
func (p *parser) jika() (*Perintah, error) {
	syarat, err := p.ekspresi()
	if err != nil {
		return nil, err
	}
	c := &Perintah{Jenis: "jika", Nilai: syarat}
	if c.Maka, err = p.blok(); err != nil {
		return nil, err
	}
	switch {
	case p.adalah("atau"):
		p.maju()
		if !p.adalah("jika") {
			return nil, p.salah("setelah 'atau' harus 'jika'")
		}
		p.maju()
		lanjut, err := p.jika()
		if err != nil {
			return nil, err
		}
		c.Lain = []*Perintah{lanjut}
	case p.adalah("lainnya"):
		p.maju()
		if c.Lain, err = p.blok(); err != nil {
			return nil, err
		}
	}
	return c, nil
}

// Urutan prioritas: atau, dan, bukan, perbandingan, + -, * / %.
func (p *parser) ekspresi() (*Ekspresi, error) {
	return p.biner(p.dan, "atau")
}

func (p *parser) dan() (*Ekspresi, error) {
	return p.biner(p.bukan, "dan")
}

func (p *parser) bukan() (*Ekspresi, error) {
	if !p.adalah("bukan") {
		return p.banding()
	}
	t := p.maju()
	e, err := p.bukan()
	if err != nil {
		return nil, err
	}
	return &Ekspresi{Op: "bukan", Kiri: e, Baris: t.Baris}, nil
}

func (p *parser) banding() (*Ekspresi, error) {
	kiri, err := p.jumlah()
	if err != nil {
		return nil, err
	}
	for _, op := range []string{"==", "!=", "<", ">", "<=", ">="} {
		if p.adalah(op) {
			t := p.maju()
			kanan, err := p.jumlah()
			if err != nil {
				return nil, err
			}
			return &Ekspresi{Op: op, Kiri: kiri, Kanan: kanan, Baris: t.Baris}, nil
		}
	}
	return kiri, nil
}

// jumlah menangani + dan -, prioritas paling rendah.
func (p *parser) jumlah() (*Ekspresi, error) {
	return p.biner(p.kali, "+", "-")
}

// kali menangani *, / dan %.
func (p *parser) kali() (*Ekspresi, error) {
	return p.biner(p.tunggal, "*", "/", "%")
}

func (p *parser) biner(lanjut func() (*Ekspresi, error), ops ...string) (*Ekspresi, error) {
	kiri, err := lanjut()
	if err != nil {
		return nil, err
	}
	for {
		cocok := false
		for _, op := range ops {
			cocok = cocok || p.adalah(op)
		}
		if !cocok {
			return kiri, nil
		}
		t := p.maju()
		kanan, err := lanjut()
		if err != nil {
			return nil, err
		}
		kiri = &Ekspresi{Op: t.Isi, Kiri: kiri, Kanan: kanan, Baris: t.Baris}
	}
}

// tunggal membaca satu nilai beserta [nomor] di belakangnya.
func (p *parser) tunggal() (*Ekspresi, error) {
	e, err := p.atom()
	for err == nil && (p.adalah("[") || p.adalah(".")) {
		t := p.maju()
		if t.Isi == "." {
			n := p.maju()
			if n.Jenis != lexer.Nama {
				return nil, p.salah("setelah '.' harus nama")
			}
			e = &Ekspresi{Op: "anggota", Isi: n.Isi, Kiri: e, Baris: t.Baris}
			continue
		}
		var i *Ekspresi
		if i, err = p.ekspresi(); err != nil {
			break
		}
		if !p.adalah("]") {
			return nil, p.salah("kurung siku belum ditutup")
		}
		p.maju()
		e = &Ekspresi{Op: "indeks", Kiri: e, Kanan: i, Baris: t.Baris}
	}
	return e, err
}

// deret membaca nilai-nilai yang dipisah koma sampai tanda tutup.
func (p *parser) deret(tutup string) ([]*Ekspresi, error) {
	var hasil []*Ekspresi
	for !p.adalah(tutup) {
		e, err := p.ekspresi()
		if err != nil {
			return nil, err
		}
		hasil = append(hasil, e)
		if p.adalah(",") {
			p.maju()
		} else if !p.adalah(tutup) {
			return nil, p.salah("pisahkan nilai dengan koma lalu spasi, tutup dengan '" + tutup + "'")
		}
	}
	p.maju()
	return hasil, nil
}

func (p *parser) atom() (*Ekspresi, error) {
	t := p.lihat()
	switch {
	case t.Jenis == lexer.Angka:
		p.maju()
		op := "angka"
		for _, c := range t.Isi {
			if c == '.' {
				op = "desimal"
			}
		}
		return &Ekspresi{Op: op, Isi: t.Isi, Baris: t.Baris}, nil
	case t.Jenis == lexer.Nama:
		p.maju()
		if !p.adalah("(") {
			return &Ekspresi{Op: "var", Isi: t.Isi, Baris: t.Baris}, nil
		}
		p.maju()
		if t.Isi == "kamus" {
			tipe, err := p.isiKamus()
			if err != nil {
				return nil, err
			}
			return &Ekspresi{Op: "kamus_baru", Tipe: tipe, Baris: t.Baris}, nil
		}
		if t.Isi == "daftar" {
			tipe, err := p.tipe()
			if err != nil {
				return nil, err
			}
			if !p.adalah(")") {
				return nil, p.salah("kurung belum ditutup")
			}
			p.maju()
			return &Ekspresi{Op: "kosong", Tipe: "daftar " + tipe, Baris: t.Baris}, nil
		}
		e := &Ekspresi{Op: "panggil", Isi: t.Isi, Baris: t.Baris}
		var err error
		if e.Arg, err = p.deret(")"); err != nil {
			return nil, err
		}
		return e, nil
	case t.Jenis == lexer.Teks:
		p.maju()
		return &Ekspresi{Op: "teks", Isi: t.Isi, Baris: t.Baris}, nil
	case p.adalah("benar"), p.adalah("salah"):
		p.maju()
		return &Ekspresi{Op: "logika", Isi: t.Isi, Baris: t.Baris}, nil
	case p.adalah("kosong"):
		p.maju()
		return &Ekspresi{Op: "nihil", Baris: t.Baris}, nil
	case p.adalah("["):
		p.maju()
		isi, err := p.deret("]")
		if err != nil {
			return nil, err
		}
		return &Ekspresi{Op: "daftar", Arg: isi, Baris: t.Baris}, nil
	case p.adalah("-"):
		p.maju()
		e, err := p.tunggal()
		if err != nil {
			return nil, err
		}
		return &Ekspresi{Op: "negatif", Kiri: e, Baris: t.Baris}, nil
	case p.adalah("("):
		p.maju()
		e, err := p.ekspresi()
		if err != nil {
			return nil, err
		}
		if !p.adalah(")") {
			return nil, p.salah("kurung belum ditutup")
		}
		p.maju()
		return e, nil
	}
	return nil, p.salah("diharapkan angka, teks, nama variabel, atau '('")
}
