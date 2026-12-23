package lexer

import (
	"strings"
	"testing"
)

func TestBlok(t *testing.T) {
	token, err := Pindai("fungsi utama():\n    tampilkan \"Halo\"\n")
	if err != nil {
		t.Fatal(err)
	}
	var jenis []string
	for _, x := range token {
		jenis = append(jenis, string(x.Jenis))
	}
	mau := "KUNCI NAMA SIMBOL SIMBOL SIMBOL BARIS_BARU MASUK KUNCI TEKS BARIS_BARU KELUAR AKHIR"
	if got := strings.Join(jenis, " "); got != mau {
		t.Fatalf("dapat %s", got)
	}
}

func TestSalah(t *testing.T) {
	for _, s := range []string{`x = "belum`, "\tx = 1", "x = @", "a:\n    b\n  c"} {
		if _, err := Pindai(s); err == nil {
			t.Errorf("harusnya gagal: %q", s)
		}
	}
}
