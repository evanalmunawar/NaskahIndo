# Sintaks (draf)

- Blok memakai indentasi 4 spasi. Komentar diawali `#`.
- Desimal pakai koma (`2,5`), titik untuk ribuan (`1.000.000`). Pemisah argumen: koma lalu spasi (`tambah(1, 5)`).
- `/` memberi nilai asli (`7 / 2` = `3,5`). Hasil desimal ditampilkan maksimal 5 angka di belakang koma, dibulatkan.
- Variabel: `nama = nilai`. Tipe ditebak dari isi pertama dan tidak bisa berganti (variabel `desimal` boleh diisi `angka`).
- Percabangan: `jika`, `atau jika`, `lainnya`. Variabel yang dibuat di dalam blok hanya berlaku di blok itu.
- Perbandingan `== != < > <= >=`, logika `dan atau bukan`, nilai `benar salah`.
- Perulangan: `ulangi i dari 1 sampai 5:` (angka terakhir ikut) dan `selama syarat:`.
- Fungsi: `fungsi tambah(a: angka, b: angka) -> angka:` dengan `hasil`. Tanpa `->` berarti tidak mengembalikan nilai.
- Fungsi bawaan: `tanya_teks`, `tanya_angka`, `tanya_desimal`, `acak(dari, sampai)`.
- Daftar: `[1, 2, 3]`, kosong `daftar(angka)`, ambil `d[0]` (mulai dari 0), `tambahkan(d, x)`, `panjang(d)`. Tipe parameter: `daftar angka`.
- Struktur: `struktur Pemain:` berisi `nama: tipe`. Buat dengan `Pemain("Budi", 80)`, akses dengan `p.nama`.
- Tipe: `angka`, `desimal`, `teks`, `logika`, `daftar`.
- Kata kunci: `fungsi` `hasil` `struktur` `tampilkan` `jika` `atau` `lainnya` `ulangi` `dari` `sampai` `selama` `dan` `bukan` `benar` `salah` `tunda` `pakai`
- Bawaan memori: `alokasikan`, `bebaskan`.
