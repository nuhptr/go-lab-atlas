package main

import "fmt"

/**
 * concat menggabungkan dua string menjadi satu string baru sebagai latihan
 * deklarasi parameter dan nilai kembalian (return value) pada fungsi Go.
 */
func concat(firstString string, secondString string) string {
	// Operator + pada string menggabungkan kedua teks secara berurutan.
	return firstString + secondString
}

/**
 * testConcat menjalankan pengujian fungsi concat lalu mencetak hasil penggabungan
 * dua string ke terminal.
 */
func testConcat(firstString string, secondString string) {
	fmt.Println(concat(firstString, secondString))
}

/**
 * runFunctionsIntroExercise menjalankan latihan pengenalan fungsi di Go dengan
 * beberapa pasangan string uji.
 */
func runFunctionsIntroExercise() {
	testConcat("Lane,", " happy birthday!")
	testConcat("Elon,", " hope that Tesla thing works out")
	testConcat("Go", " is fantastic")
}
