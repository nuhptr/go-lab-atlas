package main

import (
	"errors"
	"fmt"
)

/**
 * getLogger menerapkan teknik function currying dengan menerima fungsi formatter
 * dua string dan mengembalikan fungsi logger baru yang langsung mencetak hasilnya.
 */
func getLogger(formatter func(string, string) string) func(string, string) {
	// Fungsi yang dikembalikan menangkap parameter formatter melalui closure.
	return func(first, second string) {
		fmt.Println(formatter(first, second))
	}
}

/**
 * testCurrying membuat logger menggunakan formatter yang diberikan lalu mencetak
 * setiap pesan error dalam daftar errorList.
 */
func testCurrying(first string, errorList []error, formatter func(string, string) string) {
	defer fmt.Println("====================================")
	logger := getLogger(formatter)
	fmt.Println("Logs:")

	for _, currentError := range errorList {
		logger(first, currentError.Error())
	}
}

/**
 * colonDelimit menggabungkan dua string dengan pemisah tanda titik dua (": ").
 */
func colonDelimit(first, second string) string {
	return first + ": " + second
}

/**
 * commaDelimit menggabungkan dua string dengan pemisah tanda koma (", ").
 */
func commaDelimit(first, second string) string {
	return first + ", " + second
}

/**
 * runCurryingExercise menjalankan latihan function currying untuk mencatat log
 * error server database dan server email menggunakan pemisah berbeda.
 */
func runCurryingExercise() {
	databaseErrors := []error{
		errors.New("out of memory"),
		errors.New("cpu is pegged"),
		errors.New("networking issue"),
		errors.New("invalid syntax"),
	}
	testCurrying("Error on database server", databaseErrors, colonDelimit)

	mailErrors := []error{
		errors.New("email too large"),
		errors.New("non alphanumeric symbols found"),
	}
	testCurrying("Error on mail server", mailErrors, commaDelimit)
}
