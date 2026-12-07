package main

import "fmt"

/**
 * runFormattingStringExercise mendemonstrasikan pembuatan string terformat
 * menggunakan fmt.Sprintf sebelum mencetaknya ke terminal.
 */
func runFormattingStringExercise() {
	const nama string = "Saul Goodman"
	const tingkatBukaEmail float64 = 30.5

	// fmt.Sprintf mengembalikan string hasil format (%s untuk string, %.1f untuk float 1 angka desimal).
	pesan := fmt.Sprintf("Hello, %s! Your open rate is %.1f percent.", nama, tingkatBukaEmail)

	// Mencetak string yang sudah diformat ke stdout.
	fmt.Println(pesan)
}
