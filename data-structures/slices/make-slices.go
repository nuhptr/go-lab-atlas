package main

import "fmt"

/**
 * getMessageCosts menghitung biaya pengiriman setiap pesan sebesar 0.01 per karakter
 * dan mengembalikannya dalam slice float64 baru.
 * Konsep Go: alokasi slice tanpa array eksplisit menggunakan fungsi bawaan make().
 */
func getMessageCosts(messages []string) []float64 {
	// Mengalokasikan slice dengan panjang awal sesuai jumlah pesan agar tidak perlu realokasi.
	messageCosts := make([]float64, len(messages))

	for index := 0; index < len(messages); index++ {
		// Mengonversi panjang pesan ke float64 lalu mengalikannya dengan tarif per karakter.
		messageCost := float64(len(messages[index])) * 0.01
		messageCosts[index] = messageCost
	}

	return messageCosts
}

/**
 * testMessageCosts mencetak daftar pesan beserta rincian biaya masing-masing
 * untuk memverifikasi hasil perhitungan getMessageCosts.
 * Konsep Go: iterasi dua slice paralel menggunakan indeks.
 */
func testMessageCosts(messages []string) {
	costs := getMessageCosts(messages)
	fmt.Println("Messages:")

	for index := 0; index < len(messages); index++ {
		fmt.Printf(" - %v\n", messages[index])
	}

	fmt.Println("Costs:")

	for index := 0; index < len(costs); index++ {
		fmt.Printf(" - %.2f\n", costs[index])
	}

	fmt.Println("===== END REPORT =====")
}

/**
 * runMakeSlicesExercise menjalankan beberapa skenario daftar pesan
 * untuk menguji alokasi slice menggunakan make().
 */
func runMakeSlicesExercise() {
	testMessageCosts([]string{
		"Welcome to the movies!",
		"Enjoy your popcorn!",
		"Please don't talk during the movie!",
	})
	testMessageCosts([]string{
		"I don't want to be here anymore",
		"Can we go home?",
		"I'm hungry",
		"I'm bored",
	})
	testMessageCosts([]string{
		"Hello",
		"Hi",
		"Hey",
		"Hi there",
		"Hey there",
		"Hi there",
		"Hello there",
		"Hey there",
		"Hello there",
		"General Kenobi",
	})
}
