package compiler

import (
	"strings"
	"testing"
)

func TestPesanError(t *testing.T) {
	for _, u := range []struct{ sumber, mau string }{
		{"fungsi utama():\n    jika benar\n        tampilkan 1\n",
			"baris 2: diharapkan ':'\n  2 |     jika benar\n    |               ^"},
		{"fungsi utama():\n    x = @\n",
			"baris 2: karakter '@' tidak dikenal\n  2 |     x = @\n    |         ^"},
		{"fungsi utama():\n    x = 1\n    x = \"a\"\n",
			"tidak bisa diisi teks\n  3 |     x = \"a\""},
	} {
		_, err := KeC(u.sumber)
		if err == nil || !strings.Contains(err.Error(), u.mau) {
			t.Errorf("dapat:\n%v\nmau:\n%s", err, u.mau)
		}
	}
}
