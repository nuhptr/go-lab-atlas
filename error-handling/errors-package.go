package main

import (
	"errors"
	"fmt"
)

/**
 * divideWithErrorsPackage membagi angkaDibagi dengan pembagi dan membuat error
 * sederhana menggunakan errors.New apabila pembagi bernilai nol.
 * Konsep Go: penggunaan paket standar errors (errors.New) untuk membuat error statis.
 */
func divideWithErrorsPackage(angkaDibagi, pembagi float64) (float64, error) {
	// Menggunakan errors.New saat pesan error bersifat statis tanpa perlu pemformatan dinamis.
	if pembagi == 0 {
		return 0, errors.New("no dividing by 0")
	}

	return angkaDibagi / pembagi, nil
}

/**
 * testErrorsPackageDivide menguji pembagian menggunakan errors.New dan mencetak
 * hasil atau pesan kesalahannya.
 * Konsep Go: pengecekan nilai error sebelum menggunakan hasil komputasi.
 */
func testErrorsPackageDivide(angkaDibagi, pembagi float64) {
	defer fmt.Println("====================================")

	fmt.Printf("Dividing %.2f by %.2f ...\n", angkaDibagi, pembagi)

	hasilBagi, galatPembagian := divideWithErrorsPackage(angkaDibagi, pembagi)
	if galatPembagian != nil {
		fmt.Println(galatPembagian)

		return
	}

	fmt.Printf("Quotient: %.2f\n", hasilBagi)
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
