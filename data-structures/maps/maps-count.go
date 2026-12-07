package main

import (
	"crypto/md5"
	"fmt"
	"io"
)

/**
 * getUserIDCounts menghitung frekuensi kemunculan setiap identifier pengguna
 * ke dalam map[string]int.
 * Konsep Go: pola frequency counter menggunakan map dan pemeriksaan keberadaan kunci.
 */
func getUserIDCounts(daftarPengenalPengguna []string) map[string]int {
	petaJumlah := map[string]int{}

	for _, pengenalPengguna := range daftarPengenalPengguna {
		// Menginisialisasi nilai awal 0 secara eksplisit jika kunci belum terdaftar.
		if _, tersedia := petaJumlah[pengenalPengguna]; !tersedia {
			petaJumlah[pengenalPengguna] = 0
		}

		// Menambah jumlah kemunculan pengenal pengguna saat ini.
		petaJumlah[pengenalPengguna]++
	}

	return petaJumlah
}

/**
 * testUserIDCounts menjalankan penghitungan frekuensi pada kumpulan identifier
 * dan menampilkan hasil jumlah kemunculan untuk beberapa kunci pilihan.
 */
func testUserIDCounts(daftarPengenalPengguna []string, daftarPengenalPilihan []string) {
	fmt.Printf("Generating counts for %v user IDs...\n", len(daftarPengenalPengguna))

	hasilHitung := getUserIDCounts(daftarPengenalPengguna)
	fmt.Println("Counts from select IDs:")

	for _, kunciPilihan := range daftarPengenalPilihan {
		jumlahKemunculan := hasilHitung[kunciPilihan]
		fmt.Printf(" - %s: %d\n", kunciPilihan, jumlahKemunculan)
	}

	fmt.Println("=====================================")
}

/**
 * runMapsCountExercise membangkitkan 10.000 prefix hash MD5 sebagai data uji
 * untuk mendemonstrasikan penghitungan frekuensi menggunakan map.
 */
func runMapsCountExercise() {
	daftarPengenalPengguna := []string{}

	for indeks := 0; indeks < 10000; indeks++ {
		penulisHash := md5.New()
		_, _ = io.WriteString(penulisHash, fmt.Sprint(indeks))
		kunciHeksadesimal := fmt.Sprintf("%x", penulisHash.Sum(nil))
		// Mengambil dua karakter heksadesimal pertama sebagai bucket pengenal.
		daftarPengenalPengguna = append(daftarPengenalPengguna, kunciHeksadesimal[:2])
	}

	testUserIDCounts(daftarPengenalPengguna, []string{"00", "ff", "dd"})
	testUserIDCounts(daftarPengenalPengguna, []string{"aa", "12", "32"})
	testUserIDCounts(daftarPengenalPengguna, []string{"bb", "33"})
}
