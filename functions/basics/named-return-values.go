package main

import "fmt"

/**
 * yearsUntilEvents menghitung sisa tahun hingga seseorang mencapai usia dewasa,
 * usia legal minum, dan usia legal menyewa mobil menggunakan named return values.
 */
func yearsUntilEvents(age int) (yearsUntilAdult, yearsUntilDrinking, yearsUntilCarRental int) {
	// Variabel named return otomatis dideklarasikan di awal fungsi dengan zero value (0).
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

	// Naked return otomatis mengembalikan seluruh variabel named return pada signature fungsi.
	return
}

/**
 * testNamedReturnValues menjalankan pengujian yearsUntilEvents untuk usia tertentu
 * dan mencetak sisa tahun menuju masing-masing tonggak usia.
 */
func testNamedReturnValues(age int) {
	fmt.Println("Age:", age)
	yearsUntilAdult, yearsUntilDrinking, yearsUntilCarRental := yearsUntilEvents(age)
	fmt.Println("You are an adult in", yearsUntilAdult, "years")
	fmt.Println("You can drink in", yearsUntilDrinking, "years")
	fmt.Println("You can rent a car in", yearsUntilCarRental, "years")
	fmt.Println("====================================")
}

/**
 * runNamedReturnValuesExercise menjalankan seluruh skenario latihan named return values
 * dengan beberapa variasi usia.
 */
func runNamedReturnValuesExercise() {
	testNamedReturnValues(4)
	testNamedReturnValues(10)
	testNamedReturnValues(22)
	testNamedReturnValues(35)
}
