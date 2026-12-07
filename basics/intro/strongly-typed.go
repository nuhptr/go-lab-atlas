package main

import "fmt"

/**
 * runStronglyTypedExercise mendemonstrasikan deklarasi variabel bertipe eksplisit (string)
 * dan penggabungan string untuk membentuk header otorisasi sederhana.
 */
func runStronglyTypedExercise() {
	// Deklarasi variabel secara eksplisit dengan tipe string (strongly typed).
	var namaPengguna string = "Doris"
	var kataSandi string = "s3cr3t"

	// Operator + menggabungkan dua string menjadi satu teks "namaPengguna:kataSandi".
	fmt.Println("Authorization: Basic", namaPengguna+":"+kataSandi)
}
