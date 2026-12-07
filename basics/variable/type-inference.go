package main

import "fmt"

/**
 * runTypeInferenceExercise mendemonstrasikan inferensi tipe data di Go, di mana tipe data variabel ditentukan secara otomatis berdasarkan nilai yang diberikan saat deklarasi.
 */
func runTypeInferenceExercise() {
	// %T digunakan untuk mencetak tipe data dari variabel.
	biayaSenPerPesan := 0.02
	fmt.Printf("The type of biayaSenPerPesan is %T\n", biayaSenPerPesan)
}
