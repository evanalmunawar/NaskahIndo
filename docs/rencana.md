# NaskahIndo

> Pemrograman dengan bahasa sendiri.

| | |
|---|---|
| Sintaks | Bahasa Indonesia |
| Domain | System programming dan general-purpose |
| Ekstensi | `.nsk` |
| Compiler | `naskah`, ditulis dengan Go |
| Target | Native executable |

## 1. Desain (usulan)

| Bagian | Pilihan |
|---|---|
| Blok kode | Indentasi 4 spasi |
| Tipe data | Statis, ditebak otomatis |
| Memori | Manual dengan `alokasikan`, `bebaskan`, dan `tunda`; tanpa garbage collector |
| Kompilasi | `.nsk` diubah ke kode C, lalu compiler C menghasilkan executable |

## 2. Contoh sintaks

```
struktur Pemain:
    nama: teks
    skor: angka

fungsi tambah(a: angka, b: angka) -> angka:
    hasil a + b

fungsi utama():
    p = alokasikan(Pemain)
    tunda bebaskan(p)          # dijalankan saat fungsi selesai

    p.nama = "Budi"
    p.skor = tambah(70, 15)

    jika p.skor >= 80:
        tampilkan p.nama
    lainnya:
        tampilkan "Coba lagi"

    ulangi i dari 1 sampai 3:  # 3 ikut dihitung
        tampilkan i
```

## 3. Alur compiler

```mermaid
flowchart LR
    A[.nsk] --> B[Lexer] --> C[Parser] --> D[Pemeriksa tipe] --> E[Pembuat kode C] --> F[Compiler C] --> G[Executable]
```

Perintah: `naskah bangun halo.nsk` dan `naskah jalan halo.nsk`.

## 4. Tahapan

| Tahap | Isi | Selesai jika |
|---|---|---|
| 1 | Lexer, parser, `tampilkan`, hitungan | `halo.nsk` jadi executable |
| 2 | Variabel, tipe, `jika` | Salah tipe ditolak saat kompilasi |
| 3 | Perulangan dan fungsi | Program tebak angka jalan |
| 4 | `struktur`, pointer, memori manual | Bisa membuat linked list |
| 5 | Modul, file, pesan error rapi | Bisa membuat alat baris perintah |
| 6 | Memanggil pustaka C | Bisa memakai SDL atau fungsi OS |
| 7 | Self-hosting (jangka panjang) | `naskah` ditulis ulang dengan NaskahIndo |

## 5. Belum diputuskan
- Cara melindungi dari kesalahan memori (misalnya cek batas daftar)
- Backend setelah C: LLVM atau buatan sendiri
- Dukungan tanpa sistem operasi (kernel, mikrokontroler)
