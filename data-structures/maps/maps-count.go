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
func getUserIDCounts(userIdentifiers []string) map[string]int {
	countMap := map[string]int{}

	for _, identifier := range userIdentifiers {
		// Menginisialisasi nilai awal 0 secara eksplisit jika kunci belum terdaftar.
		if _, exists := countMap[identifier]; !exists {
			countMap[identifier] = 0
		}

		// Menambah jumlah kemunculan identifier saat ini.
		countMap[identifier]++
	}

	return countMap
}

/**
 * testUserIDCounts menjalankan penghitungan frekuensi pada kumpulan identifier
 * dan menampilkan hasil jumlah kemunculan untuk beberapa kunci pilihan.
 */
func testUserIDCounts(userIdentifiers []string, selectedIdentifiers []string) {
	fmt.Printf("Generating counts for %v user IDs...\n", len(userIdentifiers))

	counts := getUserIDCounts(userIdentifiers)
	fmt.Println("Counts from select IDs:")

	for _, selectedKey := range selectedIdentifiers {
		countValue := counts[selectedKey]
		fmt.Printf(" - %s: %d\n", selectedKey, countValue)
	}

	fmt.Println("=====================================")
}

/**
 * runMapsCountExercise membangkitkan 10.000 prefix hash MD5 sebagai data uji
 * untuk mendemonstrasikan penghitungan frekuensi menggunakan map.
 */
func runMapsCountExercise() {
	userIdentifiers := []string{}

	for index := 0; index < 10000; index++ {
		hashWriter := md5.New()
		_, _ = io.WriteString(hashWriter, fmt.Sprint(index))
		hexKey := fmt.Sprintf("%x", hashWriter.Sum(nil))
		// Mengambil dua karakter heksadesimal pertama sebagai bucket identifier.
		userIdentifiers = append(userIdentifiers, hexKey[:2])
	}

	testUserIDCounts(userIdentifiers, []string{"00", "ff", "dd"})
	testUserIDCounts(userIdentifiers, []string{"aa", "12", "32"})
	testUserIDCounts(userIdentifiers, []string{"bb", "33"})
}
