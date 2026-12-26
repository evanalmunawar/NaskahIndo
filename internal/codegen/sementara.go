package codegen

import (
	"fmt"
	"strings"

	"naskahindo/internal/parser"
)

// sementaraC mencatat teks yang dibuat di dalam blok 'sementara' lalu membebaskannya.
const sementaraC = `
static char **nsk_catatan = NULL;
static size_t nsk_banyak = 0, nsk_muat = 0;
static int nsk_dalam = 0; /* kedalaman blok sementara */

/* Catat teks yang baru dibuat. */
static inline const char *nsk_catat(const char *s) {
    if (!nsk_dalam) return s;
    if (nsk_banyak == nsk_muat) {
        nsk_muat = nsk_muat ? nsk_muat * 2 : 64;
        nsk_catatan = realloc(nsk_catatan, nsk_muat * sizeof *nsk_catatan);
        if (!nsk_catatan) exit(1);
    }
    nsk_catatan[nsk_banyak++] = (char *)s;
    return s;
}
/* Salin teks yang disimpan ke luar, agar tidak ikut dibebaskan. */
static inline const char *nsk_awet(const char *s) {
    if (!nsk_dalam) return s;
    char *baru = strdup(s);
    if (!baru) exit(1);
    return baru;
}
typedef struct { size_t tanda; const char *bawa; } NskBlok;
static inline NskBlok nsk_mulai(void) {
    nsk_dalam++;
    return (NskBlok){nsk_banyak, NULL};
}
static inline void nsk_selesai(NskBlok *b) {
    while (nsk_banyak > b->tanda) free(nsk_catatan[--nsk_banyak]);
    nsk_dalam--;
    if (b->bawa) nsk_catat(b->bawa); /* hasil fungsi pindah ke pemanggil */
}
`

// sementaraDaftarC ditulis sesudah daftarC karena memakai NskDaftar.
const sementaraDaftarC = `
/* Untuk pisah dan baca_baris: teks baru yang langsung masuk daftar. */
static void nsk_tambahkan_potongan(NskDaftar *d, const char *s) {
    if (nsk_dalam) d->sementara = 1;
    nsk_tambahkan_t(d, nsk_catat(s));
}
/* Daftar yang dibawa keluar blok harus punya salinan teksnya sendiri. */
static inline NskDaftar *nsk_awet_daftar(NskDaftar *d) {
    if (d && d->sementara) {
        for (int64_t i = 0; i < d->n; i++) {
            d->isi[i].t = strdup(d->isi[i].t);
            if (!d->isi[i].t) exit(1);
        }
        d->sementara = 0;
    }
    return d;
}
`

// blokLuar adalah nama blok 'sementara' terluar di fungsi yang sedang ditulis.
var blokLuar string

func sementara(b *strings.Builder, c *parser.Perintah) {
	nama := fmt.Sprintf("nsk_s%p", c)
	terluar := blokLuar == ""
	if terluar {
		blokLuar = nama
	}
	fmt.Fprintf(b, "    {\n    NskBlok %s __attribute__((cleanup(nsk_selesai))) = nsk_mulai();\n", nama)
	blok(b, c.Maka)
	b.WriteString("    }\n")
	if terluar {
		blokLuar = ""
	}
}

// awet menulis nilai yang akan disimpan di tempat yang bisa hidup lebih lama dari blok.
func awet(e *parser.Ekspresi) string {
	if e.Tipe == "teks" {
		return "nsk_awet(" + ekspresi(e) + ")"
	}
	if e.Tipe == "daftar teks" {
		return "nsk_awet_daftar(" + ekspresi(e) + ")"
	}
	return ekspresi(e)
}

// teksBaru benar bila pemanggilan fungsi ini membuat teks baru di memori.
func teksBaru(e *parser.Ekspresi) bool {
	if e.Tipe != "teks" || e.Nomor >= 0 {
		return false // fungsi buatan pengguna sudah mencatat teksnya sendiri
	}
	// teks(teks) dan teks(logika) tidak membuat apa-apa.
	return e.Isi != "teks" || e.Arg[0].Tipe != "teks" && e.Arg[0].Tipe != "logika"
}
