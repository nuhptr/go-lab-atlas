package main

import "fmt"

/**
 * maxMessages menghitung jumlah maksimum pesan yang dapat dikirim sebelum total
 * biaya melebihi batas anggaran menggunakan perulangan for tanpa kondisi berhenti eksplisit.
 */
func maxMessages(threshold float64) int {
	totalCost := 0.0

	// Kondisi di tengah loop dikosongkan sehingga loop berhenti melalui return di dalam if.
	for index := 0; ; index++ {
		totalCost += 1 + (float64(index) * 0.01)

		if totalCost > threshold {
			return index
		}
	}
}

/**
 * testMaxMessages menjalankan pengujian fungsi maxMessages untuk batas biaya
 * tertentu dan mencetak jumlah maksimum pesan yang dapat dikirim.
 */
func testMaxMessages(threshold float64) {
	fmt.Printf("Threshold: %.2f\n", threshold)
	maximumMessages := maxMessages(threshold)
	fmt.Printf("Maximum messages that can be sent: = %v\n", maximumMessages)
	fmt.Println("===============================================================")
}

/**
 * runOmitConditionExercise menjalankan latihan perulangan for tanpa klausa kondisi
 * menggunakan beberapa variasi nilai ambang batas biaya.
 */
func runOmitConditionExercise() {
	testMaxMessages(10.00)
	testMaxMessages(20.00)
	testMaxMessages(30.00)
	testMaxMessages(40.00)
	testMaxMessages(50.00)
}
