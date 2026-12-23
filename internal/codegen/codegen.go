package codegen

import (
	"fmt"
	"strings"

	"naskahindo/internal/parser"
)

const awal = `#include <inttypes.h>
#include <stdio.h>
#include <stdlib.h>

static void nsk_cek_nol(int nol, int baris) {
    if (nol) {
        fprintf(stderr, "baris %d: pembagian dengan nol\n", baris);
        exit(1);
    }
}
static int64_t nsk_bagi(int64_t a, int64_t b, int baris) {
    nsk_cek_nol(b == 0, baris);
    return a / b;
}
static int64_t nsk_sisa(int64_t a, int64_t b, int baris) {
    nsk_cek_nol(b == 0, baris);
    return a % b;
}

int main(void) {
`

// Hasilkan mengubah Program yang sudah diperiksa menjadi kode C.
func Hasilkan(p *parser.Program) string {
	var b strings.Builder
	b.WriteString(awal)
	for _, e := range p.Tampilkan {
		format := map[string]string{
			"angka":   `"%" PRId64 "\n"`,
			"desimal": `"%g\n"`,
			"teks":    `"%s\n"`,
		}[e.Tipe]
		fmt.Fprintf(&b, "    printf(%s, %s);\n", format, ekspresi(e))
	}
	b.WriteString("    return 0;\n}\n")
	return b.String()
}

func ekspresi(e *parser.Ekspresi) string {
	switch e.Op {
	case "angka":
		// Buang nol di depan agar C tidak membacanya sebagai oktal.
		s := strings.TrimLeft(e.Isi, "0")
		if s == "" {
			s = "0"
		}
		return "INT64_C(" + s + ")"
	case "desimal":
		return e.Isi
	case "teks":
		return teks(e.Isi)
	case "negatif":
		return "(-" + ekspresi(e.Kiri) + ")"
	}
	a, b := ekspresi(e.Kiri), ekspresi(e.Kanan)
	if e.Tipe == "angka" && (e.Op == "/" || e.Op == "%") {
		nama := map[string]string{"/": "nsk_bagi", "%": "nsk_sisa"}[e.Op]
		return fmt.Sprintf("%s(%s, %s, %d)", nama, a, b, e.Baris)
	}
	return "(" + a + " " + e.Op + " " + b + ")"
}

// teks menulis literal string C yang aman.
func teks(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, c := range []byte(s) {
		if c >= 32 && c < 127 && c != '\\' && c != '"' && c != '?' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "\\%03o", c)
		}
	}
	b.WriteByte('"')
	return b.String()
}
