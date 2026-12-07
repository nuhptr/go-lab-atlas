package main

import "fmt"

/**
 * printPrimes mencetak seluruh bilangan prima hingga batas maximumNumber dengan
 * memanfaatkan kata kunci continue dan break untuk mempercepat pengecekan faktor pembagi.
 */
func printPrimes(maximumNumber int) {
	// Memeriksa setiap kandidat bilangan mulai dari 2 sampai maximumNumber.
	for candidate := 2; candidate <= maximumNumber; candidate++ {
		if candidate == 2 {
			fmt.Println(candidate)
			continue
		}

		// Bilangan genap selain 2 pasti bukan prima, sehingga langsung dilewati dengan continue.
		if candidate%2 == 0 {
			continue
		}

		isPrime := true

		// Pengecekan pembagi cukup sampai akar kuadrat kandidat (divisor*divisor <= candidate).
		for divisor := 3; divisor*divisor <= candidate; divisor++ {
			if candidate%divisor == 0 {
				isPrime = false
				// Hentikan loop bagian dalam segera setelah ditemukan faktor pembagi.
				break
			}
		}

		if isPrime {
			fmt.Println(candidate)
		}
	}
}

/**
 * testPrintPrimes menjalankan pengujian fungsi printPrimes untuk batas angka tertentu
 * dan mencetak pemisah antar hasil pengujian.
 */
func testPrintPrimes(maximumNumber int) {
	fmt.Printf("Primes up to %v:\n", maximumNumber)
	printPrimes(maximumNumber)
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
