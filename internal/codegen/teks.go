package codegen

// teksC berisi kode C untuk mengolah teks dan mata uang.
const teksC = `
static const char *nsk_gabung(const char *a, const char *b) {
    size_t x = strlen(a), y = strlen(b);
    char *s = malloc(x + y + 1);
    if (!s) exit(1);
    memcpy(s, a, x);
    memcpy(s + x, b, y + 1);
    return s;
}
/* s += b. Bila variabel ini satu-satunya pemakai teksnya, teks dipanjangkan di
   tempat dengan ruang cadangan. Bila tidak, dibuat teks baru. */
static void nsk_sambung_teks(const char **tempat, const char *b) {
    NskCatatan **c = nsk_cari(*tempat);
    if (!c || (*c)->pakai != 1) {
        nsk_ganti_teks(tempat, nsk_daftarkan(nsk_gabung(*tempat, b)));
        return;
    }
    NskCatatan *r = *c;
    if (!r->muat) {
        r->panjang = strlen(r->s);
        r->muat = r->panjang + 1;
    }
    int diri = b == r->s; /* s += s */
    size_t n = diri ? r->panjang : strlen(b), perlu = r->panjang + n + 1;
    char *s = (char *)r->s;
    if (perlu > r->muat) {
        size_t muat = r->muat;
        while (muat < perlu) muat *= 2;
        *c = r->lanjut; /* alamat bisa pindah, jadi catatannya dipasang ulang */
        s = realloc(s, muat);
        if (!s) { fputs("memori habis\n", stderr); exit(1); }
        size_t i = nsk_sidik(s, nsk_muat_tabel);
        r->s = s;
        r->muat = muat;
        r->lanjut = nsk_tabel[i];
        nsk_tabel[i] = r;
        *tempat = s;
    }
    memcpy(s + r->panjang, diri ? s : b, n);
    r->panjang += n;
    s[r->panjang] = '\0';
}
static int64_t nsk_panjang_teks(const char *s) {
    int64_t n = 0;
    for (; *s; s++) n += (*s & 0xC0) != 0x80; /* hitung huruf UTF-8, bukan byte */
    return n;
}
/* Alamat huruf ke-n (bukan byte ke-n). */
static const char *nsk_huruf_ke(const char *s, int64_t n) {
    for (; *s; s++)
        if ((*s & 0xC0) != 0x80 && n-- == 0) break;
    return s;
}
static char *nsk_salin_bagian(const char *s, size_t n) {
    char *baru = malloc(n + 1);
    if (!baru) exit(1);
    memcpy(baru, s, n);
    baru[n] = '\0';
    return baru;
}
/* s[i]: satu huruf, mulai dari 0. */
static const char *nsk_huruf(const char *s, int64_t i, int baris) {
    const char *awal = i < 0 ? "" : nsk_huruf_ke(s, i);
    if (!*awal) {
        fprintf(stderr, "baris %d: nomor %" PRId64 " di luar teks (panjang %" PRId64 ")\n", baris, i, nsk_panjang_teks(s));
        exit(1);
    }
    return nsk_salin_bagian(awal, (size_t)(nsk_huruf_ke(awal, 1) - awal));
}
/* Ambil satu huruf lalu geser penunjuk ke huruf berikutnya. */
static const char *nsk_huruf_lanjut(const char **p) {
    const char *awal = *p;
    *p = nsk_huruf_ke(awal, 1);
    return nsk_salin_bagian(awal, (size_t)(*p - awal));
}
/* Huruf dari nomor 'dari' sampai 'sampai', keduanya ikut. */
static const char *nsk_potong(const char *s, int64_t dari, int64_t sampai) {
    int64_t n = nsk_panjang_teks(s);
    if (dari < 0 || sampai >= n || sampai < dari - 1) {
        fprintf(stderr, "potong: nomor %" PRId64 " sampai %" PRId64 " di luar teks (panjang %" PRId64 ")\n", dari, sampai, n);
        exit(1);
    }
    const char *awal = nsk_huruf_ke(s, dari);
    return nsk_salin_bagian(awal, (size_t)(nsk_huruf_ke(s, sampai + 1) - awal));
}
static int64_t nsk_posisi(const char *s, const char *kata) {
    const char *p = strstr(s, kata);
    if (!p) return -1;
    int64_t n = 0;
    for (; s < p; s++) n += (*s & 0xC0) != 0x80;
    return n;
}
static const char *nsk_ganti(const char *s, const char *lama, const char *baru) {
    size_t l = strlen(lama), b = strlen(baru), n = 0;
    if (!l) { fputs("ganti: teks yang dicari tidak boleh kosong\n", stderr); exit(1); }
    for (const char *p = s; (p = strstr(p, lama)); p += l) n++;
    char *hasil = malloc(strlen(s) - n * l + n * b + 1), *t = hasil;
    if (!hasil) exit(1);
    for (const char *p; (p = strstr(s, lama)); s = p + l) {
        memcpy(t, s, (size_t)(p - s));
        t += p - s;
        memcpy(t, baru, b);
        t += b;
    }
    strcpy(t, s);
    return hasil;
}
/* Hanya huruf A-Z yang diubah; huruf lain dibiarkan. */
static const char *nsk_ubah_huruf(const char *s, char dari, char sampai, int geser) {
    char *h = nsk_salin_bagian(s, strlen(s));
    for (char *p = h; *p; p++)
        if (*p >= dari && *p <= sampai) *p = (char)(*p + geser);
    return h;
}
static const char *nsk_huruf_besar(const char *s) { return nsk_ubah_huruf(s, 'a', 'z', 'A' - 'a'); }
static const char *nsk_huruf_kecil(const char *s) { return nsk_ubah_huruf(s, 'A', 'Z', 'a' - 'A'); }
static const char *nsk_teks_t(const char *s) { return s; }
static const char *nsk_teks_l(int x) { return x ? "benar" : "salah"; }
static const char *nsk_teks_g(int64_t x) { return nsk_format(x, "H BBBB TTTT"); }
static const char *nsk_teks_a(int64_t x) {
    char b[64] = {0};
    nsk_tujuan = b;
    nsk_tulis_angka(x);
    nsk_tujuan = NULL;
    return strdup(b);
}
static const char *nsk_teks_d(double x) {
    char b[512] = {0};
    nsk_tujuan = b;
    nsk_tulis_desimal(x, 0);
    nsk_tujuan = NULL;
    return strdup(b);
}
/* Hanya mengatur tampilan, tidak mengubah kurs. */
static const char *nsk_uang(double x, const char *kode) {
    static const char *daftar[][2] = {{"IDR", "Rp"}, {"USD", "US$"}, {"EUR", "€"}, {"GBP", "£"},
        {"JPY", "¥"}, {"SGD", "S$"}, {"MYR", "RM"}};
    if (!strcmp(kode, "IDR")) return nsk_rupiah(x);
    if (!isfinite(x) || fabs(x) >= 1e15) { fputs("uang: angka terlalu besar\n", stderr); exit(1); }
    const char *lambang = NULL;
    for (size_t i = 0; i < sizeof daftar / sizeof daftar[0]; i++)
        if (!strcmp(kode, daftar[i][0])) lambang = daftar[i][1];
    if (!lambang) {
        fprintf(stderr, "mata uang \"%s\" belum dikenal\n", kode);
        exit(1);
    }
    int pecahan = strcmp(kode, "JPY") ? 100 : 1;
    long long n = llround(fabs(x) * pecahan);
    char b[128] = {0};
    if (x < 0 && n) strcat(b, "-");
    strcat(b, lambang);
    nsk_tujuan = b + strlen(b);
    nsk_tulis_angka(n / pecahan);
    if (pecahan == 100) {
        nsk_put(',');
        nsk_put((char)('0' + n % 100 / 10));
        nsk_put((char)('0' + n % 10));
    }
    nsk_tujuan = NULL;
    return strdup(b);
}
`
