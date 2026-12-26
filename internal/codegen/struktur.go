package codegen

import (
	"fmt"
	"strings"

	"naskahindo/internal/parser"
)

// Nama struktur dan anggotanya disandikan agar selalu sah di C.
func namaStruktur(n string) string { return fmt.Sprintf("struct nsk_s_%x", n) }
func namaAnggota(n string) string  { return fmt.Sprintf("f_%x", n) }

func definisi(b *strings.Builder, daftar []*parser.Struktur) {
	for _, s := range daftar {
		b.WriteString(namaStruktur(s.Nama) + ";\n")
	}
	for _, s := range daftar {
		b.WriteString(namaStruktur(s.Nama) + " {\n")
		for _, a := range s.Isi {
			fmt.Fprintf(b, "    %s %s;\n", tipeC(a.Tipe), namaAnggota(a.Nama))
		}
		b.WriteString("};\n")
		// Saat struktur dibebaskan, teks di dalamnya ikut dilepas.
		t := namaStruktur(s.Nama)
		fmt.Fprintf(b, "static inline void nsk_buang_s_%x(%s *p) {\n    if (!p) return;\n", s.Nama, t)
		for _, a := range s.Isi {
			if a.Tipe == "teks" {
				fmt.Fprintf(b, "    nsk_lepas(p->%s);\n", namaAnggota(a.Nama))
			}
		}
		b.WriteString("    free(p);\n}\n")
		fmt.Fprintf(b, "static inline void nsk_tunda_s_%x(%s ***p) { nsk_buang_s_%x(**p); **p = NULL; }\n", s.Nama, t, s.Nama)
	}
}

// buat mengalokasikan struktur lalu mengisinya berurutan.
func buat(e *parser.Ekspresi, isi []string) string {
	n := fmt.Sprintf("nsk_o%p", e)
	var b strings.Builder
	fmt.Fprintf(&b, "({ %s *%s = calloc(1, sizeof *%s); if (!%s) exit(1); ", namaStruktur(e.Tipe), n, n, n)
	for i, a := range e.Arg {
		if a.Tipe == "teks" {
			fmt.Fprintf(&b, "nsk_ganti_teks(&%s->%s, %s); ", n, isi[i], ekspresi(a))
		} else {
			fmt.Fprintf(&b, "%s->%s = %s; ", n, isi[i], ekspresi(a))
		}
	}
	b.WriteString(n + "; })")
	return b.String()
}

// anggotaC mengakses p.nama setelah memastikan p tidak kosong.
func anggotaC(e *parser.Ekspresi) string {
	return fmt.Sprintf("((%s)nsk_isi(%s, %d))->%s", tipeC(e.Kiri.Tipe), ekspresi(e.Kiri), e.Baris, namaAnggota(e.Isi))
}
