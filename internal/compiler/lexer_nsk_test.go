package compiler

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"naskahindo/internal/lexer"
)

// Lexer versi NaskahIndo harus memberi hasil yang sama dengan lexer Go.
func TestLexerNaskah(t *testing.T) {
	dir := t.TempDir()
	program := filepath.Join(dir, "lexer.exe")
	if err := BangunBerkas("../../alat/lexer.nsk", program); err != nil {
		t.Fatal(err)
	}
	harapan := func(sumber string) string {
		token, err := lexer.Pindai(sumber)
		if err != nil {
			return err.Error() + "\n"
		}
		var b strings.Builder
		for _, k := range token {
			fmt.Fprintf(&b, "%3d  %-10s %s\n", k.Baris, k.Jenis, k.Isi)
		}
		return b.String()
	}
	kasus := []string{
		"",
		"fungsi utama():\r\n    tampilkan \"a\\r\\n\\t\\\"\\\\\\q\"\r\n",
		"x = 1.000,5\n",
		"a += 1\nb -= 2\nc *= 3\nd /= 4\ne %= 5\n",
		"x = 1.00\n",
		"x = 1,2,3\n",
		"x = \"belum ditutup\n",
		"x = 1 ? 2\n",
		"jika benar:\n\ttampilkan 1\n",
		"jika benar:\n        x = 1\n    y = 2\n",
		"jika a >= 1:\n    jika b != 2: # komentar\n\n        c -> d",
	}
	for _, pola := range []string{"../../alat/*.nsk", "../../examples/*.nsk", "../../examples/*/*.nsk"} {
		berkas, _ := filepath.Glob(pola)
		for _, f := range berkas {
			isi, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			kasus = append(kasus, string(isi))
		}
	}
	nsk := filepath.Join(dir, "a.nsk")
	for _, sumber := range kasus {
		if err := os.WriteFile(nsk, []byte(sumber), 0o644); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command(program, nsk).CombinedOutput()
		var keluar *exec.ExitError
		if err != nil && !errors.As(err, &keluar) {
			t.Fatal(err)
		}
		if mau := harapan(sumber); string(out) != mau {
			t.Errorf("sumber %q\ndapat: %.300q\nmau:   %.300q", sumber, out, mau)
		}
	}
}
