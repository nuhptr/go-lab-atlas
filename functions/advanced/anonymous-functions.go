package main

import "fmt"

/**
 * printReports mencetak laporan biaya setiap pesan dengan meneruskan anonymous function
 * secara langsung sebagai argumen kalkulator biaya ke printCostReport.
 */
func printReports(messages []string) {
	for _, message := range messages {
		// Fungsi anonim didefinisikan langsung di tempat pemanggilan tanpa nama fungsi.
		printCostReport(func(messageText string) int {
			return len(messageText) * 2
		}, message)
	}
}

/**
 * testAnonymousFunctions menjalankan pengujian printReports untuk daftar pesan tertentu.
 */
func testAnonymousFunctions(messages []string) {
	defer fmt.Println("====================================")
	printReports(messages)
}

/**
 * printCostReport menghitung biaya sebuah pesan menggunakan fungsi costCalculator
 * lalu mencetak teks pesan beserta biayanya dalam satuan sen.
 */
func printCostReport(costCalculator func(string) int, message string) {
	cost := costCalculator(message)
	fmt.Printf(`Message: "%s" Cost: %v cents`, message, cost)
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
