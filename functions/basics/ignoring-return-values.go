package main

import "fmt"

/**
 * getNames mengembalikan dua nilai bertipe string (nama depan dan nama belakang)
 * untuk mendemonstrasikan multiple return values di Go.
 */
func getNames() (string, string) {
	return "John", "Doe"
}

/**
 * runIgnoringReturnValuesExercise mendemonstrasikan penggunaan blank identifier (_)
 * untuk mengabaikan nilai kembalian fungsi yang tidak diperlukan.
 */
func runIgnoringReturnValuesExercise() {
	// Blank identifier (_) membuang nilai nama belakang agar tidak memicu error unused variable.
	namaDepan, _ := getNames()
	fmt.Println("Welcome to Textio,", namaDepan)
}
