package main

import "fmt"

/**
 * maxMessages menghitung jumlah maksimum pesan yang dapat dikirim sebelum total
 * biaya melebihi batas anggaran menggunakan perulangan for tanpa kondisi berhenti eksplisit.
 */
func maxMessages(ambangBatas float64) int {
	totalBiaya := 0.0

	// Kondisi di tengah loop dikosongkan sehingga loop berhenti melalui return di dalam if.
	for indeks := 0; ; indeks++ {
		totalBiaya += 1 + (float64(indeks) * 0.01)

		if totalBiaya > ambangBatas {
			return indeks
		}
	}
}

/**
 * testMaxMessages menjalankan pengujian fungsi maxMessages untuk batas biaya
 * tertentu dan mencetak jumlah maksimum pesan yang dapat dikirim.
 */
func testMaxMessages(ambangBatas float64) {
	fmt.Printf("Threshold: %.2f\n", ambangBatas)
	jumlahMaksimumPesan := maxMessages(ambangBatas)
	fmt.Printf("Maximum messages that can be sent: = %v\n", jumlahMaksimumPesan)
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
