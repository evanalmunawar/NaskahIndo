// Package compiler merangkai semua tahap kompilasi.
package compiler

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"naskahindo/internal/checker"
	"naskahindo/internal/codegen"
	"naskahindo/internal/lexer"
	"naskahindo/internal/parser"
)

// KeC menerjemahkan kode NaskahIndo menjadi kode C.
func KeC(sumber string) (string, error) {
	token, err := lexer.Pindai(sumber)
	if err != nil {
		return "", err
	}
	program, err := parser.Urai(token)
	if err != nil {
		return "", err
	}
	if err := checker.Periksa(program); err != nil {
		return "", err
	}
	return codegen.Hasilkan(program), nil
}

// Bangun membuat executable di lokasi keluaran.
func Bangun(sumber, keluaran string) error {
	kode, err := KeC(sumber)
	if err != nil {
		return err
	}
	cc, err := cariCC()
	if err != nil {
		return err
	}
	c := exec.Command(cc, "-std=gnu11", "-O2", "-fwrapv", "-o", keluaran, "-x", "c", "-", "-lm")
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
