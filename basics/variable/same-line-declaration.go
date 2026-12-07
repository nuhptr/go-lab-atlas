package main

import "fmt"

/**
 * runSameLineDeclarationExercise mendemonstrasikan deklarasi dan inisialisasi
 * beberapa variabel sekaligus dalam satu baris menggunakan short declaration (:=).
 */
func runSameLineDeclarationExercise() {
	// Deklarasi dua variabel dengan tipe berbeda (float64 dan string) dalam satu baris.
	rataRataTingkatBuka, pesanTampilan := .23, "is the average open rate for email campaigns."

	// fmt.Println mencetak nilai dari variabel rataRataTingkatBuka dan pesanTampilan ke konsol.
	fmt.Println(rataRataTingkatBuka, pesanTampilan)
}
