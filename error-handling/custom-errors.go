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
func (divisionError divideError) Error() string {
	return fmt.Sprintf("can not divide %v by zero", divisionError.dividend)
}

/**
 * divideWithCustomError membagi dividend dengan divisor dan mengembalikan
 * divideError jika divisor bernilai nol.
 * Konsep Go: mengembalikan struct custom error sebagai tipe interface error.
 */
func divideWithCustomError(dividend, divisor float64) (float64, error) {
	// Jika pembagi bernilai nol, kembalikan struct divideError yang memenuhi interface error.
	if divisor == 0 {
		return 0, divideError{dividend: dividend}
	}

	return dividend / divisor, nil
}

/**
 * testCustomDivideError menguji operasi pembagian dengan custom error dan
 * mencetak hasil pembagian atau pesan error kustomnya.
 * Konsep Go: fmt.Println otomatis memanggil method Error() ketika menerima nilai bertipe error.
 */
func testCustomDivideError(dividend, divisor float64) {
	defer fmt.Println("====================================")

	fmt.Printf("Dividing %.2f by %.2f ...\n", dividend, divisor)

	quotient, divisionError := divideWithCustomError(dividend, divisor)
	if divisionError != nil {
		fmt.Println(divisionError)

		return
	}

	fmt.Printf("Quotient: %.2f\n", quotient)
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
