package main

import (
	"fmt"
)

/**
 * divideError merepresentasikan tipe error kustom ketika terjadi percobaan
 * pembagian dengan angka nol, dengan menyimpan nilai angka yang dibagi (dividend).
 * Konsep Go: custom error type berupa struct yang mengimplementasikan interface bawaan error.
 */
type divideError struct {
	dividend float64
}

/**
 * Error mengembalikan representasi teks dari divideError sehingga struct ini
 * secara implisit memenuhi interface bawaan error di Go.
 * Konsep Go: implementasi method Error() string pada tipe kustom.
 */
func (galatPembagian divideError) Error() string {
	return fmt.Sprintf("can not divide %v by zero", galatPembagian.dividend)
}

/**
 * divideWithCustomError membagi angkaDibagi dengan pembagi dan mengembalikan
 * divideError jika pembagi bernilai nol.
 * Konsep Go: mengembalikan struct custom error sebagai tipe interface error.
 */
func divideWithCustomError(angkaDibagi, pembagi float64) (float64, error) {
	// Jika pembagi bernilai nol, kembalikan struct divideError yang memenuhi interface error.
	if pembagi == 0 {
		return 0, divideError{dividend: angkaDibagi}
	}

	return angkaDibagi / pembagi, nil
}

/**
 * testCustomDivideError menguji operasi pembagian dengan custom error dan
 * mencetak hasil pembagian atau pesan error kustomnya.
 * Konsep Go: fmt.Println otomatis memanggil method Error() ketika menerima nilai bertipe error.
 */
func testCustomDivideError(angkaDibagi, pembagi float64) {
	defer fmt.Println("====================================")

	fmt.Printf("Dividing %.2f by %.2f ...\n", angkaDibagi, pembagi)

	hasilBagi, galatPembagian := divideWithCustomError(angkaDibagi, pembagi)
	if galatPembagian != nil {
		fmt.Println(galatPembagian)

		return
	}

	fmt.Printf("Quotient: %.2f\n", hasilBagi)
}

/**
 * runCustomErrorsExercise menjalankan latihan pembuatan dan penggunaan custom
 * error type untuk kasus pembagian dengan nol maupun pembagian normal.
 */
func runCustomErrorsExercise() {
	testCustomDivideError(10, 0)
	testCustomDivideError(10, 2)
	testCustomDivideError(15, 30)
	testCustomDivideError(6, 3)
}
