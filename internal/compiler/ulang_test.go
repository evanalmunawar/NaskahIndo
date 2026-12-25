package compiler

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestBerhentiLewati(t *testing.T) {
	program := filepath.Join(t.TempDir(), "ulang.exe")
	err := Bangun(`fungsi utama():
    ulangi i dari 1 sampai 5:
        sementara:
            jika i == 2 atau i == 5:
                lewati
            jika i == 4:
                berhenti
            tampilkan "i " + teks(i)
    ulangi i dari 1 sampai 3:
        lewati
    n = 0
    selama n < 10:
        n = n + 1
        ulangi j dari 1 sampai 3:
            berhenti
        jika n < 9:
            lewati
        tampilkan n
`, program)
	if err != nil {
		t.Fatal(err)
	}
	if keluaran, err := exec.Command(program).Output(); err != nil || string(keluaran) != "i 1\ni 3\n9\n10\n" {
		t.Fatalf("dapat %q, %v", keluaran, err)
	}
	for _, isi := range []string{"berhenti", "jika benar:\n        lewati"} {
		if _, err := KeC("fungsi utama():\n    " + isi + "\n"); err == nil {
			t.Errorf("harusnya ditolak: %s", isi)
		}
	}
}
