package main

import (
	"fmt"
	"strings"
)

/**
 * removeProfanity menyensor kata-kata kurang pantas secara langsung pada nilai
 * string yang ditunjuk oleh pointer pointerPesan.
 * Konsep Go: dereference pointer (*pointerPesan) untuk membaca dan memodifikasi nilai asli di memori.
 */
func removeProfanity(pointerPesan *string) {
	// Membaca nilai string asli dari alamat memori yang ditunjuk pointer.
	isiPesan := *pointerPesan
	isiPesan = strings.ReplaceAll(isiPesan, "dang", "****")
	isiPesan = strings.ReplaceAll(isiPesan, "shoot", "*****")
	isiPesan = strings.ReplaceAll(isiPesan, "heck", "****")
	// Menulis kembali hasil sensor ke alamat memori asli melalui pointer.
	*pointerPesan = isiPesan
}

/**
 * testRemoveProfanity meneruskan alamat memori (&pesan) dari setiap pesan
 * ke removeProfanity dan mencetak hasil modifikasi in-place.
 * Konsep Go: operator address-of (&) untuk membuat pointer ke sebuah variabel.
 */
func testRemoveProfanity(daftarPesan []string) {
	for _, pesan := range daftarPesan {
		// Mengirim pointer ke variabel pesan agar fungsi dapat mengubah isinya langsung.
		removeProfanity(&pesan)
		fmt.Println(pesan)
	}
}

/**
 * runPointersPracticeExercise menjalankan beberapa daftar pesan untuk
 * mendemonstrasikan mutasi string melalui pointer.
 */
func runPointersPracticeExercise() {
	daftarPesanPertama := []string{
		"well shoot, this is awful",
		"dang robots",
		"dang them to heck",
	}

	daftarPesanKedua := []string{
		"well shoot",
		"Allan is going straight to heck",
		"dang... that's a tough break",
	}

	testRemoveProfanity(daftarPesanPertama)
	testRemoveProfanity(daftarPesanKedua)
}
