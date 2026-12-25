// Package compiler merangkai semua tahap kompilasi.
package compiler

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"naskahindo/internal/checker"
	"naskahindo/internal/codegen"
	"naskahindo/internal/parser"
)

// KeC menerjemahkan kode NaskahIndo (tanpa modul) menjadi kode C.
func KeC(sumber string) (string, error) {
	_, kode, err := terjemahkan(sumber)
	return kode, err
}

func terjemahkan(sumber string) (*parser.Program, string, error) {
	program, err := urai(sumber)
	if err != nil {
		return nil, "", err
	}
	if len(program.Pakai) > 0 {
		return nil, "", errors.New("'pakai' hanya bisa dikompilasi dari file")
	}
	kode, err := selesaikan(program, map[string]string{"": sumber})
	return program, kode, err
}

// selesaikan memeriksa tipe lalu membuat kode C. sumber berisi kode tiap file;
// file utama memakai kunci kosong.
func selesaikan(program *parser.Program, sumber map[string]string) (string, error) {
	if err := checker.Periksa(program); err != nil {
		berkas, _, ada := strings.Cut(err.Error(), ": baris ")
		if !ada {
			berkas = ""
		}
		return "", denganKode(err, sumber[berkas])
	}
	return codegen.Hasilkan(program), nil
}

// Bangun membuat executable dari kode sumber tanpa modul.
func Bangun(sumber, keluaran string) error {
	program, kode, err := terjemahkan(sumber)
	if err != nil {
		return err
	}
	return kompilasiC(kode, keluaran, program.Pustaka)
}

// BangunBerkas membuat executable dari file beserta modulnya.
func BangunBerkas(berkas, keluaran string) error {
	sumber, err := os.ReadFile(berkas)
	if err != nil {
		return err
	}
	program, err := urai(string(sumber))
	if err != nil {
		return err
	}
	semua := map[string]string{"": string(sumber)}
	if err := gabungModul(program, filepath.Dir(berkas), filepath.Base(berkas), semua); err != nil {
		return err
	}
	kode, err := selesaikan(program, semua)
	if err != nil {
		return err
	}
	return kompilasiC(kode, keluaran, program.Pustaka)
}

func kompilasiC(kode, keluaran string, luar []*parser.Pustaka) error {
	cc, err := cariCC()
	if err != nil {
		return err
	}
	// Deklarasi pustaka yang tidak cocok dengan header harus gagal, bukan ditebak C.
	argumen := []string{"-std=gnu11", "-O2", "-fwrapv",
		"-Werror=implicit-function-declaration", "-Werror=int-conversion", "-Werror=incompatible-pointer-types",
		"-o", keluaran}
	var pustaka []string
	if strings.HasPrefix(kode, codegen.TandaGrafis) {
		hasil, err := exec.Command("sdl2-config", "--cflags", "--libs").Output()
		if err != nil {
			return errors.New("SDL2 belum terpasang, jalankan: sudo apt install libsdl2-dev")
		}
		pustaka = strings.Fields(string(hasil))
	}
	for _, l := range luar {
		if l.Tautan != "" {
			pustaka = append(pustaka, "-l"+l.Tautan)
		}
	}
	argumen = append(argumen, "-x", "c", "-", "-x", "none")
	argumen = append(argumen, pustaka...)
	c := exec.Command(cc, append(argumen, "-lm")...)
	c.Stdin = strings.NewReader(kode)
	c.Stderr = os.Stderr
	if err := c.Run(); err != nil {
		return fmt.Errorf("compiler C gagal: %w", err)
	}
	return nil
}

func cariCC() (string, error) {
	for _, nama := range []string{os.Getenv("CC"), "gcc", "clang"} {
		if nama == "" {
			continue
		}
		if jalur, err := exec.LookPath(nama); err == nil {
			return jalur, nil
		}
	}
	return "", errors.New("compiler C tidak ditemukan, pasang GCC atau Clang")
}
