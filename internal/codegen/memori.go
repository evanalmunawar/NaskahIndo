package codegen

import (
	"fmt"
	"strings"

	"naskahindo/internal/parser"
)

// memoriC berisi kode C untuk membebaskan memori.
const memoriC = `
static void *nsk_ada(const void *p) {
    if (!p) {
        fputs("memori sudah dibebaskan, tidak bisa dipakai lagi\n", stderr);
        exit(1);
    }
    return (void *)p;
}
static void *nsk_isi(const void *p, int baris) {
    if (!p) {
        fprintf(stderr, "baris %d: struktur ini kosong atau sudah dibebaskan\n", baris);
        exit(1);
    }
    return (void *)p;
}
/* Dipanggil otomatis oleh 'tunda'. p menunjuk ke alamat variabel. */
static void nsk_tunda_struktur(void **p) {
    void *isi;
    memcpy(&isi, *p, sizeof isi);
    free(isi);
    isi = NULL;
    memcpy(*p, &isi, sizeof isi);
}
`

const tundaDaftarC = `
static void nsk_hapus_daftar(NskDaftar *d) {
    if (d) {
        free(d->isi);
        free(d);
    }
}
static void nsk_tunda_daftar(NskDaftar ***p) {
    nsk_hapus_daftar(**p);
    **p = NULL;
}
`

// bebaskan menulis kode untuk bebaskan(x), langsung atau ditunda.
func bebaskan(b *strings.Builder, c *parser.Perintah) {
	x := c.Nilai.Arg[0]
	daftar := strings.HasPrefix(x.Tipe, "daftar ")
	v := ekspresi(x)
	switch {
	case c.Tunda && adalahKamus(x.Tipe):
		fmt.Fprintf(b, "    NskKamus **nsk_u%p __attribute__((cleanup(nsk_tunda_kamus))) = &%s;\n", c, v)
	case adalahKamus(x.Tipe):
		fmt.Fprintf(b, "    nsk_hapus_kamus(nsk_ada(%s)); %s = NULL;\n", v, v)
	case c.Tunda && daftar:
		fmt.Fprintf(b, "    NskDaftar **nsk_u%p __attribute__((cleanup(nsk_tunda_daftar))) = &%s;\n", c, v)
	case c.Tunda:
		fmt.Fprintf(b, "    void *nsk_u%p __attribute__((cleanup(nsk_tunda_struktur))) = &%s;\n", c, v)
	case daftar:
		fmt.Fprintf(b, "    nsk_hapus_daftar(nsk_ada(%s)); %s = NULL;\n", v, v)
	default:
		fmt.Fprintf(b, "    free(nsk_ada(%s)); %s = NULL;\n", v, v)
	}
}
