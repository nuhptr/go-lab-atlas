package main

import (
	"errors"
	"fmt"
)

/**
 * getLogger menerapkan teknik function currying dengan menerima fungsi pemformat
 * dua string dan mengembalikan fungsi logger baru yang langsung mencetak hasilnya.
 */
func getLogger(pemformat func(string, string) string) func(string, string) {
	// Fungsi yang dikembalikan menangkap parameter pemformat melalui closure.
	return func(teksPertama, teksKedua string) {
		fmt.Println(pemformat(teksPertama, teksKedua))
	}
}

/**
 * testCurrying membuat logger menggunakan pemformat yang diberikan lalu mencetak
 * setiap pesan error dalam daftar daftarGalat.
 */
func testCurrying(teksPertama string, daftarGalat []error, pemformat func(string, string) string) {
	defer fmt.Println("====================================")
	pencatatLog := getLogger(pemformat)
	fmt.Println("Logs:")

	for _, galatSaatIni := range daftarGalat {
		pencatatLog(teksPertama, galatSaatIni.Error())
	}
}

/**
 * colonDelimit menggabungkan dua string dengan pemisah tanda titik dua (": ").
 */
func colonDelimit(teksPertama, teksKedua string) string {
	return teksPertama + ": " + teksKedua
}

/**
 * commaDelimit menggabungkan dua string dengan pemisah tanda koma (", ").
 */
func commaDelimit(teksPertama, teksKedua string) string {
	return teksPertama + ", " + teksKedua
}

/**
 * runCurryingExercise menjalankan latihan function currying untuk mencatat log
 * error server database dan server email menggunakan pemisah berbeda.
 */
func runCurryingExercise() {
	daftarGalatBasisData := []error{
		errors.New("out of memory"),
		errors.New("cpu is pegged"),
		errors.New("networking issue"),
		errors.New("invalid syntax"),
	}
	testCurrying("Error on database server", daftarGalatBasisData, colonDelimit)

	daftarGalatEmail := []error{
		errors.New("email too large"),
		errors.New("non alphanumeric symbols found"),
	}
	testCurrying("Error on mail server", daftarGalatEmail, commaDelimit)
}
