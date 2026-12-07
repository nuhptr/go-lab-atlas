package main

import "fmt"

/**
 * sumNumbers menjumlahkan sejumlah argumen angka bertipe float64 yang jumlahnya dinamis.
 * Konsep Go: fungsi variadic (...float64) yang menerima argumen sebagai slice.
 */
func sumNumbers(daftarAngka ...float64) float64 {
	jumlahTotal := 0.0

	// Parameter variadic diperlakukan seperti slice biasa di dalam tubuh fungsi.
	for indeks := 0; indeks < len(daftarAngka); indeks++ {
		angka := daftarAngka[indeks]
		jumlahTotal += angka
	}

	return jumlahTotal
}

/**
 * testSumNumbers meneruskan argumen variadic ke sumNumbers menggunakan operator spread (...)
 * dan mencetak laporan total tagihan bulanan.
 * Konsep Go: meneruskan slice ke fungsi variadic dengan sintaks slice...
 */
func testSumNumbers(daftarAngka ...float64) {
	// Operator spread (...) membongkar slice daftarAngka menjadi argumen variadic individual.
	totalTagihan := sumNumbers(daftarAngka...)
	fmt.Printf("Summing %v costs...\n", len(daftarAngka))
	fmt.Printf("Bill for the month: %.2f\n", totalTagihan)
	fmt.Println("===== END REPORT =====")
}

/**
 * runVariadicFunctionsExercise menjalankan beberapa kasus uji fungsi variadic
 * dengan jumlah argumen yang berbeda-beda.
 */
func runVariadicFunctionsExercise() {
	testSumNumbers(1.0, 2.0, 3.0)
	testSumNumbers(1.0, 2.0, 3.0, 4.0, 5.0)
	testSumNumbers(1.0, 2.0, 3.0, 4.0, 5.0, 6.0, 7.0, 8.0, 9.0, 10.0)
	testSumNumbers(1.0, 2.0, 3.0, 4.0, 5.0, 6.0, 7.0, 8.0, 9.0, 10.0, 11.0, 12.0, 13.0, 14.0, 15.0)
}
