package codegen

// fileC berisi kode C untuk baca-tulis file dan mengubah teks jadi angka.
const fileC = `
static void nsk_gagal_file(const char *aksi, const char *nama) {
    fprintf(stderr, "gagal %s file \"%s\": %s\n", aksi, nama, strerror(errno));
    exit(1);
}
static void nsk_simpan(const char *nama, const char *isi, const char *mode) {
    FILE *f = fopen(nama, mode);
    if (!f) nsk_gagal_file("menulis", nama);
    int gagal = fputs(isi, f) == EOF;
    if (fclose(f) != 0 || gagal) nsk_gagal_file("menulis", nama);
}
static void nsk_tulis_file(const char *nama, const char *isi) { nsk_simpan(nama, isi, "w"); }
static void nsk_tambah_file(const char *nama, const char *isi) { nsk_simpan(nama, isi, "a"); }
static int nsk_ada_file(const char *nama) {
    FILE *f = fopen(nama, "r");
    if (f) fclose(f);
    return f != NULL;
}
/* Coba baca satu byte: folder bisa dibuka di Linux, tetapi tidak bisa dibaca. */
static int nsk_bisa_baca(const char *nama) {
    FILE *f = fopen(nama, "r");
    if (!f) return 0;
    fgetc(f);
    int bisa = !ferror(f);
    fclose(f);
    return bisa;
}
static const char *nsk_baca_file(const char *nama) {
    FILE *f = fopen(nama, "r");
    if (!f) nsk_gagal_file("membuka", nama);
    size_t n = 0, muat = 4096;
    char *s = malloc(muat);
    for (;;) {
        if (!s) { fputs("memori habis\n", stderr); exit(1); }
        n += fread(s + n, 1, muat - n - 1, f);
        if (n < muat - 1) break;
        muat *= 2;
        s = realloc(s, muat);
    }
    if (ferror(f)) nsk_gagal_file("membaca", nama);
    fclose(f);
    s[n] = '\0';
    return s;
}
static NskDaftar *nsk_baca_baris(const char *nama) {
    char *s = (char *)nsk_baca_file(nama);
    NskDaftar *d = nsk_baru();
    for (char *p = s; *p;) {
        size_t l = strcspn(p, "\n"), isi = l;
        if (isi && p[isi - 1] == '\r') isi--;
        char *baris = malloc(isi + 1);
        if (!baris) exit(1);
        memcpy(baris, p, isi);
        baris[isi] = '\0';
        nsk_tambahkan_potongan(d, baris);
        p += l + (p[l] == '\n');
    }
    free(s);
    return d;
}
static NskDaftar *nsk_pisah(const char *s, const char *pemisah) {
    size_t l = strlen(pemisah);
    NskDaftar *d = nsk_baru();
    if (!l) { /* pemisah kosong: satu huruf per isi */
        while (*s) {
            size_t isi = 1;
            while ((s[isi] & 0xC0) == 0x80) isi++;
            char *bagian = malloc(isi + 1);
            if (!bagian) exit(1);
            memcpy(bagian, s, isi);
            bagian[isi] = '\0';
            nsk_tambahkan_potongan(d, bagian);
            s += isi;
        }
        return d;
    }
    for (;;) {
        const char *q = strstr(s, pemisah);
        size_t isi = q ? (size_t)(q - s) : strlen(s);
        char *bagian = malloc(isi + 1);
        if (!bagian) exit(1);
        memcpy(bagian, s, isi);
        bagian[isi] = '\0';
        nsk_tambahkan_potongan(d, bagian);
        if (!q) return d;
        s = q + l;
    }
}
static void nsk_bukan_angka(const char *s) {
    fprintf(stderr, "\"%s\" bukan angka yang benar\n", s);
    exit(1);
}
/* Aturan cek dan ubah sama, supaya 'bisa_angka' selalu cocok dengan 'angka'. */
static int nsk_coba_angka(const char *s, int64_t *x) {
    char h[1024];
    if (strlen(s) >= sizeof h || !nsk_baca(s, h, 0)) return 0;
    errno = 0;
    *x = strtoll(h, NULL, 10);
    return !errno;
}
static int nsk_coba_desimal(const char *s, double *x) {
    char h[1024];
    if (strlen(s) >= sizeof h || !nsk_baca(s, h, 1)) return 0;
    *x = strtod(h, NULL);
    return isfinite(*x);
}
static int nsk_bisa_angka(const char *s) { int64_t x; return nsk_coba_angka(s, &x); }
static int nsk_bisa_desimal(const char *s) { double x; return nsk_coba_desimal(s, &x); }
static int64_t nsk_angka(const char *s) {
    int64_t x;
    if (!nsk_coba_angka(s, &x)) nsk_bukan_angka(s);
    return x;
}
static double nsk_desimal(const char *s) {
    double x;
    if (!nsk_coba_desimal(s, &x)) nsk_bukan_angka(s);
    return x;
}
`
