package codegen

// TandaGrafis menandai kode C yang harus dihubungkan dengan SDL2.
const TandaGrafis = "/* butuh SDL2 */\n"

// grafisC berisi kode C untuk jendela, gambar, dan tombol.
const grafisC = `
#define SDL_MAIN_HANDLED
#include <SDL.h>
static SDL_Window *nsk_layar;
static SDL_Renderer *nsk_kuas;
static Uint32 nsk_waktu;

static void nsk_cek_layar(void) {
    if (!nsk_kuas) { fputs("panggil jendela(...) lebih dulu\n", stderr); exit(1); }
}
static void nsk_jendela(const char *judul, int64_t lebar, int64_t tinggi) {
    if (nsk_layar) { fputs("jendela sudah dibuka\n", stderr); exit(1); }
    if (SDL_Init(SDL_INIT_VIDEO) != 0) { fprintf(stderr, "SDL: %s\n", SDL_GetError()); exit(1); }
    atexit(SDL_Quit);
    nsk_layar = SDL_CreateWindow(judul, SDL_WINDOWPOS_CENTERED, SDL_WINDOWPOS_CENTERED, (int)lebar, (int)tinggi, 0);
    if (nsk_layar) nsk_kuas = SDL_CreateRenderer(nsk_layar, -1, 0);
    if (!nsk_kuas) { fprintf(stderr, "SDL: %s\n", SDL_GetError()); exit(1); }
}
static int nsk_berjalan(void) {
    nsk_cek_layar();
    SDL_Event e;
    int jalan = 1;
    while (SDL_PollEvent(&e))
        if (e.type == SDL_QUIT || (e.type == SDL_KEYDOWN && e.key.keysym.sym == SDLK_ESCAPE)) jalan = 0;
    return jalan;
}
static int nsk_tombol(const char *nama) {
    static const struct { const char *n; SDL_Scancode k; } t[] = {
        {"kiri", SDL_SCANCODE_LEFT}, {"kanan", SDL_SCANCODE_RIGHT}, {"atas", SDL_SCANCODE_UP},
        {"bawah", SDL_SCANCODE_DOWN}, {"spasi", SDL_SCANCODE_SPACE}};
    nsk_cek_layar();
    for (int i = 0; i < 5; i++)
        if (!strcmp(nama, t[i].n)) return SDL_GetKeyboardState(NULL)[t[i].k] != 0;
    fprintf(stderr, "tombol \"%s\" tidak dikenal\n", nama);
    exit(1);
}
static void nsk_warna(const char *nama) {
    static const struct { const char *n; Uint8 r, g, b; } w[] = {
        {"hitam", 0, 0, 0}, {"putih", 255, 255, 255}, {"merah", 220, 50, 47},
        {"hijau", 60, 180, 75}, {"biru", 40, 110, 220}, {"kuning", 250, 210, 40}};
    nsk_cek_layar();
    for (int i = 0; i < 6; i++)
        if (!strcmp(nama, w[i].n)) { SDL_SetRenderDrawColor(nsk_kuas, w[i].r, w[i].g, w[i].b, 255); return; }
    fprintf(stderr, "warna \"%s\" tidak dikenal\n", nama);
    exit(1);
}
static void nsk_bersihkan(const char *warna) {
    nsk_warna(warna);
    SDL_RenderClear(nsk_kuas);
}
static void nsk_kotak(double x, double y, double l, double t, const char *warna) {
    nsk_warna(warna);
    SDL_Rect r = {(int)x, (int)y, (int)l, (int)t};
    SDL_RenderFillRect(nsk_kuas, &r);
}
static void nsk_judul(const char *judul) {
    nsk_cek_layar();
    SDL_SetWindowTitle(nsk_layar, judul);
}
/* Tampilkan gambar dan jaga sekitar 60 gambar per detik. */
static void nsk_perbarui(void) {
    nsk_cek_layar();
    SDL_RenderPresent(nsk_kuas);
    Uint32 lama = SDL_GetTicks() - nsk_waktu;
    if (lama < 16) SDL_Delay(16 - lama);
    nsk_waktu = SDL_GetTicks();
}
`
