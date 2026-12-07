package main

import "fmt"

/**
* runShortDeclarationExercise mendemonstrasikan deklarasi variabel menggunakan short declaration (:=) di Go, yang memungkinkan inisialisasi variabel dengan tipe data yang ditentukan secara otomatis berdasarkan nilai yang diberikan.
 */
func runShortDeclarationExercise() {
	// Deklarasi variabel dengan tipe data string menggunakan short declaration.
	nama := "John Doe"

	// Deklarasi variabel dengan tipe data int menggunakan short declaration.
	usia := 30

	// Deklarasi variabel dengan tipe data float64 menggunakan short declaration.
	tinggiBadan := 1.75

	// Deklarasi variabel dengan tipe data bool menggunakan short declaration.
	apakahPelajar := true

	// fmt.Printf memformat output dengan verb: %s (string), %d (integer), %.2f (float dengan 2 desimal), %t (boolean).
	fmt.Printf(
		"Name: %s, Age: %d, Height: %.2f, Is Student: %t\n", nama, usia, tinggiBadan, apakahPelajar,
	)
}
