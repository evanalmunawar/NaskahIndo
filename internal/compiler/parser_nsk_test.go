package compiler

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"naskahindo/internal/lexer"
	"naskahindo/internal/parser"
)

// Fungsi-fungsi di bawah menulis pohon parser Go dalam bentuk yang sama
// dengan bentuk_pohon di alat/ekspresi.nsk.
func simpulPohon(op, isi, tipe string, anak ...string) string {
	tipe, baris, ada := strings.Cut(tipe, "\x00")
	s := "(" + op + " '" + isi + "' '" + tipe + "'"
	if ada && baris != "0" {
		s += " @" + baris
	}
	for _, a := range anak {
		s += " " + a
	}
	return s + ")"
}

// tandaBaris disisipkan sesudah tipe, sama seperti " @N" di bentuk_pohon.
func tandaBaris(n int) string { return "\x00" + strconv.Itoa(n) }

func pohonEkspresi(e *parser.Ekspresi) string {
	var anak []string
	for _, a := range append([]*parser.Ekspresi{e.Kiri, e.Kanan}, e.Arg...) {
		if a != nil {
			anak = append(anak, pohonEkspresi(a))
		}
	}
	return simpulPohon(e.Op, e.Isi, e.Tipe+tandaBaris(e.Baris), anak...)
}

func pohonBlok(nama string, blok []*parser.Perintah) string {
	var anak []string
	for _, c := range blok {
		anak = append(anak, pohonPerintah(c))
	}
	return simpulPohon(nama, "", "", anak...)
}

func pohonPerintah(c *parser.Perintah) string {
	var anak []string
	tambah := func(nama string, e *parser.Ekspresi) {
		if e != nil && e.Op != "" {
			anak = append(anak, simpulPohon(nama, "", "", pohonEkspresi(e)))
		}
	}
	tambah("target", c.Target)
	tambah("nilai", c.Nilai)
	tambah("sampai", c.Sampai)
	tambah("langkah", c.Langkah)
	if c.Maka != nil {
		anak = append(anak, pohonBlok("maka", c.Maka))
	}
	if c.Lain != nil {
		anak = append(anak, pohonBlok("lain", c.Lain))
	}
	tipe := ""
	if c.Tunda {
		tipe = "tunda"
	}
	if c.Jenis == "berhenti" || c.Jenis == "lewati" {
		tipe += tandaBaris(c.Nilai.Baris)
	}
	return simpulPohon(c.Jenis, c.Nama, tipe, anak...)
}

func pohonParam(param []*parser.Param) []string {
	var anak []string
	for _, a := range param {
		anak = append(anak, simpulPohon("param", a.Nama, a.Tipe))
	}
	return anak
}

func pohonProgram(p *parser.Program) string {
	var b strings.Builder
	tulis := func(s string) { b.WriteString(s + "\n") }
	for _, m := range p.Pakai {
		tulis(simpulPohon("pakai", m, ""))
	}
	for _, s := range p.Struktur {
		tulis(simpulPohon("struktur", s.Nama, tandaBaris(s.Baris), pohonParam(s.Isi)...))
	}
	for _, k := range p.Konstanta {
		tulis(simpulPohon("konstanta", k.Nama, tandaBaris(k.Baris), pohonEkspresi(k.Nilai)))
	}
	for _, l := range p.Pustaka {
		var anak []string
		for _, f := range l.Fungsi {
			anak = append(anak, simpulPohon("fungsi", f.Nama, f.Hasil+tandaBaris(f.Baris), pohonParam(f.Param)...))
		}
		tulis(simpulPohon("pustaka", l.Header, l.Tautan+tandaBaris(l.Baris), anak...))
	}
	for _, f := range p.Fungsi {
		tulis(simpulPohon("fungsi", f.Nama, f.Hasil+tandaBaris(f.Baris), append(pohonParam(f.Param), pohonBlok("isi", f.Isi))...))
	}
	return b.String()
}

func uraiGo(sumber string) (string, error) {
	token, err := lexer.Pindai(sumber)
	if err != nil {
		return "", err
	}
	p, err := parser.Urai(token)
	if err != nil {
		return "", err
	}
	return pohonProgram(p), nil
}

// Parser versi NaskahIndo harus memberi pohon yang sama dengan versi Go.
func TestParserNaskah(t *testing.T) {
	dir := t.TempDir()
	program := filepath.Join(dir, "parser.exe")
	if err := BangunBerkas("../../alat/parser.nsk", program); err != nil {
		t.Fatal(err)
	}
	berkas := filepath.Join(dir, "a.nsk")
	jalan := func(isi string) string {
		if err := os.WriteFile(berkas, []byte(isi), 0o644); err != nil {
			t.Fatal(err)
		}
		out, _ := exec.Command(program, berkas).CombinedOutput()
		return string(out)
	}

	di := func(isi ...string) string { return "fungsi utama():\n    " + strings.Join(isi, "\n    ") + "\n" }
	sah := []string{""}
	for _, e := range []string{
		"1", "2,5", "1.000", "x", `"halo"`, "benar", "salah", "kosong",
		"1 + 2 * 3 - 4 / 5 % 6", "(1 + 2) * 3", "-x + -(1 - 2)", "- -1",
		"a == 1 atau b != 2 dan bukan c < 3", "bukan bukan a", "a <= b", "a >= b", "a > b",
		"f()", "f(1, g(x), [])", "[1, [2, 3],]", "d[0][i + 1].nama", "a.b.c[0]", "-d[0]",
		"daftar(angka)", "daftar(daftar Token)", "kamus(teks, angka)", "f(kamus(angka, teks))",
	} {
		sah = append(sah, di("tampilkan "+e))
	}
	sah = append(sah,
		di("x += 1", "d[0] -= 2", "p.skor *= 3", "x /= 4", "x %= 5", "d[i].a = f(x)"),
		di("tunda bebaskan(d)", "sementara:", "    bebaskan(d)"),
		"A = -1\nstruktur S:\n    a: kamus(teks, angka)\npakai lain\npustaka \"z.h\" tautkan \"z\":\n    fungsi f(a: angka) -> teks\n    fungsi g()\nfungsi h(a: daftar S, b: S) -> daftar daftar angka:\n    hasil kosong\n",
	)
	berkasNsk := 0
	for _, pola := range []string{"../../alat/*.nsk", "../../examples/*.nsk", "../../examples/*/*.nsk"} {
		ada, _ := filepath.Glob(pola)
		for _, f := range ada {
			isi, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			sah = append(sah, string(isi))
			berkasNsk++
		}
	}
	if berkasNsk == 0 {
		t.Fatal("tidak ada file .nsk untuk diuji")
	}
	for _, sumber := range sah {
		mau, err := uraiGo(sumber)
		if err != nil {
			t.Fatalf("%q: %v", sumber, err)
		}
		if dapat := jalan(sumber); dapat != mau {
			t.Errorf("sumber %.200q\ndapat: %.600q\nmau:   %.600q", sumber, dapat, mau)
		}
	}

	salah := []string{"tampilkan 1\n", "fungsi 1():\n", "fungsi f(a):\n", "fungsi f(a: angka b: angka):\n", "fungsi f()\n    x = 1\n",
		"struktur S\n", "struktur S:\n    a\n", "pakai 1\n", "pustaka x:\n", "pustaka \"a.h\":\nfungsi f()\n", "A = 1 2\n"}
	for _, e := range []string{
		"1 +", "(1", "[1 2]", "f(1", "d[0", "a.1", "1 2", "a < b < c", ")",
		"daftar(1)", "daftar(angka", "kamus(teks)",
	} {
		salah = append(salah, di("tampilkan "+e))
	}
	for _, c := range []string{"x", "1 = 2", "d[0] 1", "d[f()] += 1", "f() 1", "berhenti 1", "tunda f()", "tunda tampilkan 1",
		"ulangi 1", "ulangi i dari 1:", "jika x\n        x = 1", "jika x:\n        x = 1\n    atau x:"} {
		salah = append(salah, di(c))
	}
	for _, sumber := range salah {
		_, err := uraiGo(sumber)
		if err == nil {
			t.Fatalf("%q: parser Go menerima", sumber)
		}
		dapat := strings.TrimSpace(jalan(sumber))
		_, pesan, _ := strings.Cut(dapat, ": ")
		if pesan == "" || !strings.HasSuffix(err.Error(), pesan) {
			t.Errorf("%q: dapat %q, mau %q", sumber, dapat, err)
		}
	}
}
