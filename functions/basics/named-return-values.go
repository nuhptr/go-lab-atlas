package main

import "fmt"

/**
 * yearsUntilEvents menghitung sisa tahun hingga seseorang mencapai usia dewasa,
 * usia legal minum, dan usia legal menyewa mobil menggunakan named return values.
 */
func yearsUntilEvents(usia int) (sisaTahunMenujuDewasa, sisaTahunMenujuUsiaMinum, sisaTahunMenujuSewaMobil int) {
	// Variabel named return otomatis dideklarasikan di awal fungsi dengan zero value (0).
	sisaTahunMenujuDewasa = 18 - usia

	if sisaTahunMenujuDewasa < 0 {
		sisaTahunMenujuDewasa = 0
	}

	sisaTahunMenujuUsiaMinum = 21 - usia

	if sisaTahunMenujuUsiaMinum < 0 {
		sisaTahunMenujuUsiaMinum = 0
	}

	sisaTahunMenujuSewaMobil = 25 - usia

	if sisaTahunMenujuSewaMobil < 0 {
		sisaTahunMenujuSewaMobil = 0
	}

	// Naked return otomatis mengembalikan seluruh variabel named return pada signature fungsi.
	return
}

/**
 * testNamedReturnValues menjalankan pengujian yearsUntilEvents untuk usia tertentu
 * dan mencetak sisa tahun menuju masing-masing tonggak usia.
 */
func testNamedReturnValues(usia int) {
	fmt.Println("Age:", usia)
	sisaTahunMenujuDewasa, sisaTahunMenujuUsiaMinum, sisaTahunMenujuSewaMobil := yearsUntilEvents(usia)
	fmt.Println("You are an adult in", sisaTahunMenujuDewasa, "years")
	fmt.Println("You can drink in", sisaTahunMenujuUsiaMinum, "years")
	fmt.Println("You can rent a car in", sisaTahunMenujuSewaMobil, "years")
	fmt.Println("====================================")
}

/**
 * runNamedReturnValuesExercise menjalankan seluruh skenario latihan named return values
 * dengan beberapa variasi usia.
 */
func runNamedReturnValuesExercise() {
	testNamedReturnValues(4)
	testNamedReturnValues(10)
	testNamedReturnValues(22)
	testNamedReturnValues(35)
}
