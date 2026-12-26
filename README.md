# NaskahIndo

> Pemrograman dengan bahasa sendiri.

Bahasa pemrograman bersintaks bahasa Indonesia untuk system programming dan general-purpose. File `.nsk` dikompilasi oleh `naskah` menjadi native executable (lewat kode C).

**Status:** tahap awal. Sudah bisa mengompilasi variabel, `jika`, perulangan, fungsi, input keyboard, daftar, struktur, `kosong`, `bebaskan`/`tunda`, tanggal, teks, mata uang, file, modul, pustaka C, kamus, grafis 2D, `tampilkan`, dan hitungan di dalam `fungsi utama()`.

## Contoh
```
fungsi utama():
    tampilkan "Halo, dunia"
```

## Menjalankan
Butuh [Go](https://go.dev/dl/). Juga GCC atau Clang.

```
go run ./cmd/naskah jalan examples/hitung.nsk
go test ./...
```

## Struktur
| Folder | Isi |
|---|---|
| `cmd/naskah` | Perintah `naskah` |
| `internal/lexer` | Teks menjadi token |
| `internal/parser` | Token menjadi AST |
| `internal/checker` | Pemeriksa tipe |
| `internal/codegen` | AST menjadi kode C |
| `docs` | Rencana, sintaks, arsitektur |
| `examples` | Contoh program `.nsk` |
| `tests` | Uji dari program `.nsk` utuh |
