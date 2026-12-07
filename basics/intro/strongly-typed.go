package main

import "fmt"

/**
 * runStronglyTypedExercise mendemonstrasikan deklarasi variabel bertipe eksplisit (string)
 * dan penggabungan string untuk membentuk header otorisasi sederhana.
 */
func runStronglyTypedExercise() {
	// Deklarasi variabel secara eksplisit dengan tipe string (strongly typed).
	var username string = "Doris"
	var password string = "s3cr3t"

	// Operator + menggabungkan dua string menjadi satu teks "username:password".
	fmt.Println("Authorization: Basic", username+":"+password)
}
