package main

import "fmt"

/**
 * runFormattingStringExercise mendemonstrasikan pembuatan string terformat
 * menggunakan fmt.Sprintf sebelum mencetaknya ke terminal.
 */
func runFormattingStringExercise() {
	const name string = "Saul Goodman"
	const openRate float64 = 30.5

	// fmt.Sprintf mengembalikan string hasil format (%s untuk string, %.1f untuk float 1 angka desimal).
	message := fmt.Sprintf("Hello, %s! Your open rate is %.1f percent.", name, openRate)

	// Mencetak string yang sudah diformat ke stdout.
	fmt.Println(message)
}
