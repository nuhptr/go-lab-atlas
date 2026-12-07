package main

import (
	"fmt"
	"strings"
)

/**
 * removeProfanitySafely menyensor kata-kata kurang pantas melalui pointer string
 * dengan pemeriksaan nil terlebih dahulu agar tidak menyebabkan runtime panic.
 * Konsep Go: nil pointer guard sebelum melakukan dereference (*pointerPesan).
 */
func removeProfanitySafely(pointerPesan *string) {
	// Menghindari nil pointer dereference panic jika pemanggil mengirim nil.
	if pointerPesan == nil {
		return
	}

	isiPesan := *pointerPesan
	isiPesan = strings.ReplaceAll(isiPesan, "dang", "****")
	isiPesan = strings.ReplaceAll(isiPesan, "shoot", "*****")
	isiPesan = strings.ReplaceAll(isiPesan, "heck", "****")
	*pointerPesan = isiPesan
}

/**
 * testRemoveProfanitySafely menguji penyensoran pesan termasuk kasus string kosong
 * yang disimulasikan sebagai pointer nil.
 */
func testRemoveProfanitySafely(daftarPesan []string) {
	for _, pesan := range daftarPesan {
		if pesan == "" {
			// Mengirim nil secara eksplisit untuk memverifikasi keamanan fungsi.
			removeProfanitySafely(nil)
			fmt.Println("nil message detected")
		} else {
			removeProfanitySafely(&pesan)
			fmt.Println(pesan)
		}
	}
}

/**
 * runNilDereferenceExercise menjalankan skenario pengujian pointer valid dan nil
 * untuk mendemonstrasikan penanganan nil dereference yang aman.
 */
func runNilDereferenceExercise() {
	daftarPesanPertama := []string{
		"well shoot, this is awful",
		"",
		"dang robots",
		"dang them to heck",
		"",
	}

	daftarPesanKedua := []string{
		"well shoot",
		"",
		"Allan is going straight to heck",
		"dang... that's a tough break",
		"",
	}

	testRemoveProfanitySafely(daftarPesanPertama)
	testRemoveProfanitySafely(daftarPesanKedua)
}
