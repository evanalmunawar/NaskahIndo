package compiler

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"naskahindo/internal/lexer"
	"naskahindo/internal/parser"
)

func bentukPohon(e *parser.Ekspresi) string {
	s := "(" + e.Op + " '" + e.Isi + "' '" + e.Tipe + "'"
	for _, a := range append([]*parser.Ekspresi{e.Kiri, e.Kanan}, e.Arg...) {
		if a != nil {
			s += " " + bentukPohon(a)
		}
	}
	return s + ")"
}

func uraiGo(ekspresi string) (string, error) {
	token, err := lexer.Pindai("fungsi utama():\n    tampilkan " + ekspresi + "\n")
	if err != nil {
		return "", err
	}
	p, err := parser.Urai(token)
	if err != nil {
		return "", err
	}
	return bentukPohon(p.Fungsi[0].Isi[0].Nilai), nil
}

// Parser ekspresi versi NaskahIndo harus memberi pohon yang sama dengan versi Go.
func TestParserNaskah(t *testing.T) {
	dir := t.TempDir()
	program := filepath.Join(dir, "parser.exe")
	if err := BangunBerkas("../../alat/parser.nsk", program); err != nil {
		t.Fatal(err)
	}
	berkas := filepath.Join(dir, "a.txt")
	jalan := func(isi string) string {
		if err := os.WriteFile(berkas, []byte(isi), 0o644); err != nil {
			t.Fatal(err)
		}
		out, _ := exec.Command(program, berkas).CombinedOutput()
		return string(out)
	}

	sah := []string{
		"1", "2,5", "1.000", "x", `"halo"`, "benar", "salah", "kosong",
		"1 + 2 * 3 - 4 / 5 % 6", "(1 + 2) * 3", "-x + -(1 - 2)", "- -1",
		"a == 1 atau b != 2 dan bukan c < 3", "bukan bukan a", "a <= b", "a >= b", "a > b",
		"f()", "f(1, g(x), [])", "[1, [2, 3],]", "d[0][i + 1].nama", "a.b.c[0]", "-d[0]",
		"daftar(angka)", "daftar(daftar Token)", "kamus(teks, angka)", "f(kamus(angka, teks))",
	}
	var mau strings.Builder
	for _, e := range sah {
		pohon, err := uraiGo(e)
		if err != nil {
			t.Fatalf("%s: %v", e, err)
		}
		mau.WriteString(pohon + "\n")
	}
	if dapat := jalan(strings.Join(sah, "\n") + "\n"); dapat != mau.String() {
		t.Errorf("dapat:\n%s\nmau:\n%s", dapat, mau.String())
	}

	for _, e := range []string{
		"1 +", "(1", "[1 2]", "f(1", "d[0", "a.1", "1 2", "a < b < c", ")",
		"daftar(1)", "daftar(angka", "kamus(teks)",
	} {
		_, err := uraiGo(e)
		if err == nil {
			t.Fatalf("%s: parser Go menerima", e)
		}
		dapat := strings.TrimSpace(jalan(e + "\n"))
		_, pesan, _ := strings.Cut(dapat, ": ")
		if pesan == "" || !strings.HasSuffix(err.Error(), pesan) {
			t.Errorf("%s: dapat %q, mau %q", e, dapat, err)
		}
	}
}
