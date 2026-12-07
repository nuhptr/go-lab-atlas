package main

import "fmt"

/**
 * indexOfFirstBadWord mencari indeks kemunculan pertama kata terlarang di dalam
 * daftar kata pesan, dan mengembalikan -1 jika tidak ditemukan.
 * Konsep Go: perulangan for-range untuk membaca indeks dan elemen slice secara ringkas.
 */
func indexOfFirstBadWord(daftarKataPesan []string, daftarKataTerlarang []string) int {
	for indeksKata, kata := range daftarKataPesan {
		// Menggunakan blank identifier (_) karena indeks daftarKataTerlarang tidak diperlukan.
		for _, kataTerlarang := range daftarKataTerlarang {
			if kata == kataTerlarang {
				return indeksKata
			}
		}
	}

	return -1
}

/**
 * testIndexOfFirstBadWord memindai sebuah pesan terhadap daftar kata terlarang
 * lalu mencetak indeks hasil pencariannya.
 */
func testIndexOfFirstBadWord(daftarKataPesan []string, daftarKataTerlarang []string) {
	indeksDitemukan := indexOfFirstBadWord(daftarKataPesan, daftarKataTerlarang)
	fmt.Printf("Scanning message: %v for bad words:\n", daftarKataPesan)

	for _, kataTerlarang := range daftarKataTerlarang {
		fmt.Println(` -`, kataTerlarang)
	}

	fmt.Printf("Index: %v\n", indeksDitemukan)
	fmt.Println("====================================")
}

/**
 * runRangeLoopExercise menjalankan beberapa kasus uji pemindaian kata terlarang
 * menggunakan perulangan for-range.
 */
func runRangeLoopExercise() {
	daftarKataTerlarang := []string{"crap", "shoot", "dang", "frick"}
	daftarKataPesan := []string{"hey", "there", "john"}
	testIndexOfFirstBadWord(daftarKataPesan, daftarKataTerlarang)

	daftarKataPesan = []string{"ugh", "oh", "my", "frick"}
	testIndexOfFirstBadWord(daftarKataPesan, daftarKataTerlarang)

	daftarKataPesan = []string{"what", "the", "shoot", "I", "hate", "that", "crap"}
	testIndexOfFirstBadWord(daftarKataPesan, daftarKataTerlarang)
}
