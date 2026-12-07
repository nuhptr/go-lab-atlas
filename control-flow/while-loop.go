package main

import "fmt"

/**
 * getMaxMessagesToSend menghitung jumlah pesan maksimum yang bisa dikirim ketika
 * biaya pesan terus dikalikan dengan pengaliBiaya menggunakan gaya while-loop di Go.
 */
func getMaxMessagesToSend(pengaliBiaya float64, biayaMaksimumDalamSen int) int {
	biayaAktualDalamSen := 1.0
	jumlahMaksimumPesan := 0

	// Go tidak memiliki kata kunci while; perulangan for dengan satu kondisi berfungsi seperti while.
	for biayaAktualDalamSen <= float64(biayaMaksimumDalamSen) {
		jumlahMaksimumPesan++
		biayaAktualDalamSen *= pengaliBiaya
	}

	return jumlahMaksimumPesan
}

/**
 * testWhileLoop menjalankan pengujian fungsi getMaxMessagesToSend dan mencetak
 * faktor pengali, batas biaya maksimum, serta jumlah pesan yang dapat dikirim.
 */
func testWhileLoop(pengaliBiaya float64, biayaMaksimumDalamSen int) {
	jumlahMaksimumPesan := getMaxMessagesToSend(pengaliBiaya, biayaMaksimumDalamSen)
	fmt.Printf("Multiplier: %v\n",
		pengaliBiaya,
	)
	fmt.Printf("Max cost: %v\n",
		biayaMaksimumDalamSen,
	)
	fmt.Printf("Max messages you can send: %v\n",
		jumlahMaksimumPesan,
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
