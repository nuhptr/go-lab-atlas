package main

import "fmt"

/**
 * yearsUntilEventsImplicit menghitung sisa tahun menuju tiga tonggak usia dan
 * mendemonstrasikan return implisit (naked return) dibandingkan return eksplisit
 * pada fungsi yang memiliki named return values.
 */
func yearsUntilEventsImplicit(age int) (yearsUntilAdult, yearsUntilDrinking, yearsUntilCarRental int) {
	yearsUntilAdult = 18 - age

	if yearsUntilAdult < 0 {
		yearsUntilAdult = 0
	}

	yearsUntilDrinking = 21 - age

	if yearsUntilDrinking < 0 {
		yearsUntilDrinking = 0
	}

	yearsUntilCarRental = 25 - age

	if yearsUntilCarRental < 0 {
		yearsUntilCarRental = 0
	}

	// Return implisit (naked return) mengembalikan nilai variabel named return tanpa menulis ulang namanya.
	return
}

/**
 * testExplicitNamedReturns menjalankan pengujian yearsUntilEventsImplicit untuk
 * memverifikasi hasil kembalian implisit dari named return values.
 */
func testExplicitNamedReturns(age int) {
	fmt.Println("Age:", age)
	yearsUntilAdult, yearsUntilDrinking, yearsUntilCarRental := yearsUntilEventsImplicit(age)
	fmt.Println("You are an adult in", yearsUntilAdult, "years")
	fmt.Println("You can drink in", yearsUntilDrinking, "years")
	fmt.Println("You can rent a car in", yearsUntilCarRental, "years")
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
