package codegen

// bawaan berisi kode C untuk fungsi bawaan.
const bawaan = `
_Noreturn static void nsk_keluar(int64_t kode) {
    if (kode < 0 || kode > 255) {
        fputs("keluar: kode harus 0 sampai 255\n", stderr);
        exit(1);
    }
    exit((int)kode);
}
/* Argumen baris perintah, tanpa nama program. */
static int nsk_argc;
static char **nsk_argv;
static NskDaftar *nsk_argumen(void) {
    NskDaftar *d = nsk_baru();
    for (int i = 1; i < nsk_argc; i++) nsk_tambahkan_t(d, nsk_argv[i]);
    return d;
}
static const char *nsk_tanya_teks(const char *tanya) {
    char b[1024];
    fputs(tanya, stdout);
    fflush(stdout);
    if (!fgets(b, sizeof b, stdin)) {
        fputs("\nmasukan sudah habis\n", stderr);
        exit(1);
    }
    if (!strchr(b, '\n') && !feof(stdin)) {
        fputs("masukan terlalu panjang\n", stderr);
        exit(1);
    }
    b[strcspn(b, "\r\n")] = '\0';
    char *s = malloc(strlen(b) + 1);
    if (!s) exit(1);
    return strcpy(s, b);
}
/* Ubah "1.234,5" menjadi "1234.5". Hasil 0 bila tulisannya salah. */
static int nsk_baca(const char *s, char *h, int boleh_koma) {
    int n = 0, digit = 0, titik = 0;
    while (*s == ' ') s++;
    if (*s == '-') h[n++] = *s++;
    for (; *s >= '0' && *s <= '9'; s++) { h[n++] = *s; digit++; }
    if (digit == 0) return 0;
    while (*s == '.') {
        if (!titik && (digit > 3 || h[n - digit] == '0')) return 0;
        titik = 1;
        s++;
        for (int i = 0; i < 3; i++, s++) {
            if (*s < '0' || *s > '9') return 0;
            h[n++] = *s;
        }
    }
    if (boleh_koma && *s == ',' && s[1] >= '0' && s[1] <= '9') {
        h[n++] = '.';
        for (s++; *s >= '0' && *s <= '9'; s++) h[n++] = *s;
    }
    while (*s == ' ') s++;
    h[n] = '\0';
    return *s == '\0';
}
static int64_t nsk_tanya_angka(const char *tanya) {
    char h[1024];
    for (;;) {
        const char *s = nsk_tanya_teks(tanya);
        int sah = nsk_baca(s, h, 0);
        free((void *)s);
        errno = 0;
        long long x = sah ? strtoll(h, NULL, 10) : 0;
        if (sah && errno == 0) return x;
        puts("Itu bukan angka bulat, coba lagi.");
    }
}
static double nsk_tanya_desimal(const char *tanya) {
    char h[1024];
    for (;;) {
        const char *s = nsk_tanya_teks(tanya);
        int sah = nsk_baca(s, h, 1);
        free((void *)s);
        double x = sah ? strtod(h, NULL) : 0;
        if (sah && isfinite(x)) return x;
        puts("Itu bukan angka, coba lagi.");
    }
}
static int64_t nsk_acak(int64_t a, int64_t b) {
    if (a > b) {
        fputs("acak: angka pertama harus lebih kecil\n", stderr);
        exit(1);
    }
    uint64_t r = 0, lebar = (uint64_t)b - (uint64_t)a + 1;
    for (int i = 0; i < 5; i++) r = (r << 15) ^ (uint64_t)(rand() & 0x7fff);
    return (int64_t)((uint64_t)a + (lebar ? r % lebar : r));
}
`
