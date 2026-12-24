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
	Baris int
	Tipe  string // diisi oleh checker
	Nomor int    // nomor variabel, diisi oleh checker
}

// Perintah adalah "tampilkan nilai" (Nama kosong) atau "Nama = nilai".
type Perintah struct {
	Nama  string
	Nilai *Ekspresi
	Nomor int  // nomor variabel, diisi oleh checker
	Baru  bool // variabel pertama kali dibuat, diisi oleh checker
}

// Program berisi perintah di dalam fungsi utama.
type Program struct {
	Perintah []*Perintah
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
	return fmt.Errorf("baris %d: %s", p.lihat().Baris, pesan)
}

// Urai menyusun token menjadi Program.
func Urai(token []lexer.Token) (*Program, error) {
	p := &parser{token: token}
	for _, isi := range []string{"fungsi", "utama", "(", ")", ":"} {
		if p.lihat().Isi != isi {
			return nil, p.salah("program harus diawali 'fungsi utama():'")
		}
		p.maju()
	}
	if p.maju().Jenis != lexer.BarisBaru || p.maju().Jenis != lexer.Masuk {
		return nil, p.salah("isi fungsi harus di baris baru dan menjorok ke dalam")
	}

	prog := &Program{}
	for p.lihat().Jenis != lexer.Keluar {
		perintah := &Perintah{}
		switch t := p.maju(); {
		case t.Jenis == lexer.Kunci && t.Isi == "tampilkan":
		case t.Jenis == lexer.Nama && p.adalah("="):
			p.maju()
			perintah.Nama = t.Isi
		default:
			return nil, fmt.Errorf("baris %d: untuk sekarang hanya 'tampilkan' dan 'nama = nilai' yang didukung", t.Baris)
		}
		e, err := p.jumlah()
		if err != nil {
			return nil, err
		}
		if p.maju().Jenis != lexer.BarisBaru {
			return nil, fmt.Errorf("baris %d: ada sisa tulisan setelah ekspresi", e.Baris)
		}
		perintah.Nilai = e
		prog.Perintah = append(prog.Perintah, perintah)
	}
	p.maju()
	if p.lihat().Jenis != lexer.Akhir {
		return nil, p.salah("untuk sekarang hanya boleh ada fungsi utama")
	}
	return prog, nil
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

func (p *parser) tunggal() (*Ekspresi, error) {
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
		return &Ekspresi{Op: "var", Isi: t.Isi, Baris: t.Baris}, nil
	case t.Jenis == lexer.Teks:
		p.maju()
		return &Ekspresi{Op: "teks", Isi: t.Isi, Baris: t.Baris}, nil
	case p.adalah("-"):
		p.maju()
		e, err := p.tunggal()
		if err != nil {
			return nil, err
		}
		return &Ekspresi{Op: "negatif", Kiri: e, Baris: t.Baris}, nil
	case p.adalah("("):
		p.maju()
		e, err := p.jumlah()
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
