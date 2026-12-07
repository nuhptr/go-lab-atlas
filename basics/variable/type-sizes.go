package main

import "fmt"

/**
 * runTypeSizesExercise mendemonstrasikan konversi tipe eksplisit (type casting)
 * dari float64 ke int di Go yang memotong bagian desimalnya (truncation).
 */
func runTypeSizesExercise() {
	// Literal desimal secara default bertipe float64.
	accountAge := 2.6

	// Mengonversi float64 ke int akan membuang angka di belakang koma (2.6 menjadi 2, bukan dibulatkan).
	accountAgeInt := int(accountAge)

	// Menampilkan nilai sebelum dan sesudah konversi tipe.
	fmt.Printf("accountAge: %v, accountAgeInt: %v\n", accountAge, accountAgeInt)
}
