package main

import "fmt"

/**
 * runComputedConstantExercise mendemonstrasikan konstanta terhitung (computed constant)
 * di Go, yaitu konstanta yang nilainya dihitung dari konstanta lain pada saat kompilasi.
 */
func runComputedConstantExercise() {
	// Konstanta dasar yang nilainya sudah diketahui saat compile-time.
	const detikDalamMenit int = 60
	const menitDalamJam int = 60

	// Konstanta boleh dihitung dari operasi antar konstanta lain karena nilainya tetap pasti saat kompilasi.
	const detikDalamJam int = detikDalamMenit * menitDalamJam

	// Menampilkan nilai dari konstanta yang telah didefinisikan.
	fmt.Println("Seconds in an hour:", detikDalamJam)
}
