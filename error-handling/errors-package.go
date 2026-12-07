package main

import (
	"errors"
	"fmt"
)

/**
 * divideWithErrorsPackage membagi dividend dengan divisor dan membuat error
 * sederhana menggunakan errors.New apabila pembagi bernilai nol.
 * Konsep Go: penggunaan paket standar errors (errors.New) untuk membuat error statis.
 */
func divideWithErrorsPackage(dividend, divisor float64) (float64, error) {
	// Menggunakan errors.New saat pesan error bersifat statis tanpa perlu pemformatan dinamis.
	if divisor == 0 {
		return 0, errors.New("no dividing by 0")
	}

	return dividend / divisor, nil
}

/**
 * testErrorsPackageDivide menguji pembagian menggunakan errors.New dan mencetak
 * hasil atau pesan kesalahannya.
 * Konsep Go: pengecekan nilai error sebelum menggunakan hasil komputasi.
 */
func testErrorsPackageDivide(dividend, divisor float64) {
	defer fmt.Println("====================================")

	fmt.Printf("Dividing %.2f by %.2f ...\n", dividend, divisor)

	quotient, divisionError := divideWithErrorsPackage(dividend, divisor)
	if divisionError != nil {
		fmt.Println(divisionError)

		return
	}

	fmt.Printf("Quotient: %.2f\n", quotient)
}

/**
 * runErrorsPackageExercise menjalankan latihan pembuatan error menggunakan
 * paket standar errors pada beberapa pasangan bilangan.
 */
func runErrorsPackageExercise() {
	testErrorsPackageDivide(10, 0)
	testErrorsPackageDivide(10, 2)
	testErrorsPackageDivide(15, 30)
	testErrorsPackageDivide(6, 3)
}
