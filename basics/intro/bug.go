package main

import "fmt"

/**
 * runBugExercise menghitung dan menampilkan total biaya pengiriman pesan
 * dari Doris sebagai latihan konversi tipe data dan operasi aritmetika di Go.
 */
func runBugExercise() {
	// Slice string berisi daftar pesan yang diterima dari Doris.
	messagesFromDoris := []string{
		"You doing anything later??",
		"Did you get my last message?",
		"Don't leave me hanging...",
		"Please respond I'm lonely!",
	}

	// len() mengembalikan int, sehingga dikonversi ke float64 agar bisa dikalikan dengan costPerMessage.
	messageCount := float64(len(messagesFromDoris))
	costPerMessage := 0.02
	totalCost := messageCount * costPerMessage

	// fmt.Printf memformat output: %v untuk nilai umum dan %.2f untuk 2 angka di belakang koma.
	fmt.Printf(
		"You have %v messages from Doris. At $%.2f per message, that comes to a total of $%.2f.\n",
		messageCount,
		costPerMessage,
		totalCost,
	)
}
