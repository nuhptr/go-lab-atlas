package main

import "fmt"

/**
 * runConstantsExercise mendemonstrasikan deklarasi konstanta (const) di Go
 * untuk menyimpan nilai tetap yang tidak dapat diubah selama program berjalan.
 */
func runConstantsExercise() {
	// Kata kunci const dipakai untuk nilai tetap (immutable) dan tidak mendukung sintaks :=.
	const namaPaketPremium string = "Premium"
	const namaPaketDasar string = "Basic"

	// Menampilkan nilai dari konstanta yang telah didefinisikan.
	fmt.Println("Premium plan name:", namaPaketPremium)
	fmt.Println("Basic plan name:", namaPaketDasar)
}
