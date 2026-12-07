package main

import "fmt"

/**
 * printPrimes mencetak seluruh bilangan prima hingga batas batasMaksimum dengan
 * memanfaatkan kata kunci continue dan break untuk mempercepat pengecekan faktor pembagi.
 */
func printPrimes(batasMaksimum int) {
	// Memeriksa setiap kandidat bilangan mulai dari 2 sampai batasMaksimum.
	for kandidat := 2; kandidat <= batasMaksimum; kandidat++ {
		// Tagless switch menggantikan if/else if; continue di sini tetap melompat ke iterasi for berikutnya.
		switch {
		case kandidat == 2:
			fmt.Println(kandidat)
			continue
		case kandidat%2 == 0:
			// Bilangan genap selain 2 pasti bukan prima, sehingga langsung dilewati.
			continue
		}

		apakahPrima := true

		// Pengecekan pembagi cukup sampai akar kuadrat kandidat (pembagi*pembagi <= kandidat).
		// Tetap menggunakan if agar break menghentikan for loop ini (bukan keluar dari switch).
		for pembagi := 3; pembagi*pembagi <= kandidat; pembagi++ {
			if kandidat%pembagi == 0 {
				apakahPrima = false
				// Hentikan loop bagian dalam segera setelah ditemukan faktor pembagi.
				break
			}
		}

		if apakahPrima {
			fmt.Println(kandidat)
		}
	}
}

/**
 * testPrintPrimes menjalankan pengujian fungsi printPrimes untuk batas angka tertentu
 * dan mencetak pemisah antar hasil pengujian.
 */
func testPrintPrimes(batasMaksimum int) {
	fmt.Printf("Primes up to %v:\n", batasMaksimum)
	printPrimes(batasMaksimum)
	fmt.Println("===============================================================")
}

/**
 * runContinueAndBreakExercise menjalankan latihan penggunaan continue dan break
 * untuk menyaring serta mencetak bilangan prima pada beberapa batas angka.
 */
func runContinueAndBreakExercise() {
	testPrintPrimes(10)
	testPrintPrimes(20)
	testPrintPrimes(30)
}
