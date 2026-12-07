package main

import "fmt"

/**
 * yearsUntilEventsImplicit menghitung sisa tahun menuju tiga tonggak usia dan
 * mendemonstrasikan return implisit (naked return) dibandingkan return eksplisit
 * pada fungsi yang memiliki named return values.
 */
func yearsUntilEventsImplicit(usia int) (sisaTahunMenujuDewasa, sisaTahunMenujuUsiaMinum, sisaTahunMenujuSewaMobil int) {
	sisaTahunMenujuDewasa = 18 - usia

	if sisaTahunMenujuDewasa < 0 {
		sisaTahunMenujuDewasa = 0
	}

	sisaTahunMenujuUsiaMinum = 21 - usia

	if sisaTahunMenujuUsiaMinum < 0 {
		sisaTahunMenujuUsiaMinum = 0
	}

	sisaTahunMenujuSewaMobil = 25 - usia

	if sisaTahunMenujuSewaMobil < 0 {
		sisaTahunMenujuSewaMobil = 0
	}

	// Return implisit (naked return) mengembalikan nilai variabel named return tanpa menulis ulang namanya.
	return
}

/**
 * testExplicitNamedReturns menjalankan pengujian yearsUntilEventsImplicit untuk
 * memverifikasi hasil kembalian implisit dari named return values.
 */
func testExplicitNamedReturns(usia int) {
	fmt.Println("Age:", usia)
	sisaTahunMenujuDewasa, sisaTahunMenujuUsiaMinum, sisaTahunMenujuSewaMobil := yearsUntilEventsImplicit(usia)
	fmt.Println("You are an adult in", sisaTahunMenujuDewasa, "years")
	fmt.Println("You can drink in", sisaTahunMenujuUsiaMinum, "years")
	fmt.Println("You can rent a car in", sisaTahunMenujuSewaMobil, "years")
	fmt.Println("====================================")
}

/**
 * runExplicitNamedReturnsExercise menjalankan latihan perbandingan return implisit
 * dan eksplisit pada named return values dengan beberapa nilai usia.
 */
func runExplicitNamedReturnsExercise() {
	testExplicitNamedReturns(4)
	testExplicitNamedReturns(10)
	testExplicitNamedReturns(22)
	testExplicitNamedReturns(35)
}
