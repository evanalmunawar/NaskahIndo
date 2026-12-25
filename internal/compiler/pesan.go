package compiler

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"naskahindo/internal/lexer"
)

var polaBaris = regexp.MustCompile(`baris ([0-9]+):`)

// denganKode menambahkan baris kode yang salah di bawah pesan error.
// Bila posisinya diketahui, tanda ^ menunjuk ke sana.
func denganKode(err error, sumber string) error {
	m := polaBaris.FindStringSubmatch(err.Error())
	if m == nil {
		return err
	}
	no, _ := strconv.Atoi(m[1])
	baris := strings.Split(strings.ReplaceAll(sumber, "\r\n", "\n"), "\n")
	if no < 1 || no > len(baris) {
		return err
	}
	teks := []rune(strings.TrimRight(baris[no-1], " \t"))
	nomor := strconv.Itoa(no)
	tambahan := fmt.Sprintf("\n  %s | %s", nomor, string(teks))

	var g *lexer.Galat
	if errors.As(err, &g) && g.Kolom >= 1 {
		var jarak strings.Builder
		for i := 0; i < g.Kolom-1; i++ {
			if i < len(teks) && teks[i] == '\t' {
				jarak.WriteByte('\t')
			} else {
				jarak.WriteByte(' ')
			}
		}
		tambahan += fmt.Sprintf("\n  %s | %s^", strings.Repeat(" ", len(nomor)), jarak.String())
	}
	return fmt.Errorf("%w%s", err, tambahan)
}
