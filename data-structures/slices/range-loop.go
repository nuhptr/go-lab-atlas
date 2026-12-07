package main

import "fmt"

/**
 * indexOfFirstBadWord mencari indeks kemunculan pertama kata terlarang di dalam
 * daftar kata pesan, dan mengembalikan -1 jika tidak ditemukan.
 * Konsep Go: perulangan for-range untuk membaca indeks dan elemen slice secara ringkas.
 */
func indexOfFirstBadWord(messageWords []string, badWords []string) int {
	for wordIndex, word := range messageWords {
		// Menggunakan blank identifier (_) karena indeks badWords tidak diperlukan.
		for _, badWord := range badWords {
			if word == badWord {
				return wordIndex
			}
		}
	}

	return -1
}

/**
 * testIndexOfFirstBadWord memindai sebuah pesan terhadap daftar kata terlarang
 * lalu mencetak indeks hasil pencariannya.
 */
func testIndexOfFirstBadWord(messageWords []string, badWords []string) {
	foundIndex := indexOfFirstBadWord(messageWords, badWords)
	fmt.Printf("Scanning message: %v for bad words:\n", messageWords)

	for _, badWord := range badWords {
		fmt.Println(` -`, badWord)
	}

	fmt.Printf("Index: %v\n", foundIndex)
	fmt.Println("====================================")
}

/**
 * runRangeLoopExercise menjalankan beberapa kasus uji pemindaian kata terlarang
 * menggunakan perulangan for-range.
 */
func runRangeLoopExercise() {
	badWords := []string{"crap", "shoot", "dang", "frick"}
	messageWords := []string{"hey", "there", "john"}
	testIndexOfFirstBadWord(messageWords, badWords)

	messageWords = []string{"ugh", "oh", "my", "frick"}
	testIndexOfFirstBadWord(messageWords, badWords)

	messageWords = []string{"what", "the", "shoot", "I", "hate", "that", "crap"}
	testIndexOfFirstBadWord(messageWords, badWords)
}
