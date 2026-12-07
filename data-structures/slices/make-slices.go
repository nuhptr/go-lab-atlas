package main

import "fmt"

/**
 * getMessageCosts menghitung biaya pengiriman setiap pesan sebesar 0.01 per karakter
 * dan mengembalikannya dalam slice float64 baru.
 * Konsep Go: alokasi slice tanpa array eksplisit menggunakan fungsi bawaan make().
 */
func getMessageCosts(daftarPesan []string) []float64 {
	// Mengalokasikan slice dengan panjang awal sesuai jumlah pesan agar tidak perlu realokasi.
	daftarBiayaPesan := make([]float64, len(daftarPesan))

	for indeks := 0; indeks < len(daftarPesan); indeks++ {
		// Mengonversi panjang pesan ke float64 lalu mengalikannya dengan tarif per karakter.
		biayaPesan := float64(len(daftarPesan[indeks])) * 0.01
		daftarBiayaPesan[indeks] = biayaPesan
	}

	return daftarBiayaPesan
}

/**
 * testMessageCosts mencetak daftar pesan beserta rincian biaya masing-masing
 * untuk memverifikasi hasil perhitungan getMessageCosts.
 * Konsep Go: iterasi dua slice paralel menggunakan indeks.
 */
func testMessageCosts(daftarPesan []string) {
	daftarBiaya := getMessageCosts(daftarPesan)
	fmt.Println("Messages:")

	for indeks := 0; indeks < len(daftarPesan); indeks++ {
		fmt.Printf(" - %v\n", daftarPesan[indeks])
	}

	fmt.Println("Costs:")

	for indeks := 0; indeks < len(daftarBiaya); indeks++ {
		fmt.Printf(" - %.2f\n", daftarBiaya[indeks])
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
