package main

import "fmt"

/**
 * printReports mencetak laporan biaya setiap pesan dengan meneruskan anonymous function
 * secara langsung sebagai argumen kalkulator biaya ke printCostReport.
 */
func printReports(daftarPesan []string) {
	for _, pesan := range daftarPesan {
		// Fungsi anonim didefinisikan langsung di tempat pemanggilan tanpa nama fungsi.
		printCostReport(func(teksPesan string) int {
			return len(teksPesan) * 2
		}, pesan)
	}
}

/**
 * testAnonymousFunctions menjalankan pengujian printReports untuk daftar pesan tertentu.
 */
func testAnonymousFunctions(daftarPesan []string) {
	defer fmt.Println("====================================")
	printReports(daftarPesan)
}

/**
 * printCostReport menghitung biaya sebuah pesan menggunakan fungsi penghitungBiaya
 * lalu mencetak teks pesan beserta biayanya dalam satuan sen.
 */
func printCostReport(penghitungBiaya func(string) int, pesan string) {
	biaya := penghitungBiaya(pesan)
	fmt.Printf(`Message: "%s" Cost: %v cents`, pesan, biaya)
	fmt.Println()
}

/**
 * runAnonymousFunctionsExercise menjalankan latihan anonymous function dengan
 * dua kumpulan pesan uji.
 */
func runAnonymousFunctionsExercise() {
	testAnonymousFunctions([]string{
		"Here's Johnny!",
		"Go ahead, make my day",
		"You had me at hello",
		"There's no place like home",
	})

	testAnonymousFunctions([]string{
		"Hello, my name is Inigo Montoya. You killed my father. Prepare to die.",
		"May the Force be with you.",
		"Show me the money!",
		"Go ahead, make my day.",
	})
}
