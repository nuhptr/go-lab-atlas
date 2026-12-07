package main

import "fmt"

/**
 * getMaxMessagesToSend menghitung jumlah pesan maksimum yang bisa dikirim ketika
 * biaya pesan terus dikalikan dengan costMultiplier menggunakan gaya while-loop di Go.
 */
func getMaxMessagesToSend(costMultiplier float64, maxCostInPennies int) int {
	actualCostInPennies := 1.0
	maxMessagesToSend := 0

	// Go tidak memiliki kata kunci while; perulangan for dengan satu kondisi berfungsi seperti while.
	for actualCostInPennies <= float64(maxCostInPennies) {
		maxMessagesToSend++
		actualCostInPennies *= costMultiplier
	}

	return maxMessagesToSend
}

/**
 * testWhileLoop menjalankan pengujian fungsi getMaxMessagesToSend dan mencetak
 * faktor pengali, batas biaya maksimum, serta jumlah pesan yang dapat dikirim.
 */
func testWhileLoop(costMultiplier float64, maxCostInPennies int) {
	maxMessagesToSend := getMaxMessagesToSend(costMultiplier, maxCostInPennies)
	fmt.Printf("Multiplier: %v\n",
		costMultiplier,
	)
	fmt.Printf("Max cost: %v\n",
		maxCostInPennies,
	)
	fmt.Printf("Max messages you can send: %v\n",
		maxMessagesToSend,
	)
	fmt.Println("====================================")
}

/**
 * runWhileLoopExercise menjalankan seluruh skenario latihan perulangan bergaya while
 * dengan kombinasi pengali biaya dan batas anggaran berbeda.
 */
func runWhileLoopExercise() {
	testWhileLoop(1.1, 5)
	testWhileLoop(1.3, 10)
	testWhileLoop(1.35, 25)
}
