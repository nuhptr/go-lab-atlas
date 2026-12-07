package main

import "fmt"

/**
 * runTypesExercise mendemonstrasikan nilai default (zero value) dari tipe data
 * dasar di Go saat variabel dideklarasikan tanpa nilai awal.
 */
func runTypesExercise() {
	// Variabel tanpa inisialisasi otomatis mendapat zero value sesuai tipenya:
	var batasPengirimanPesanSingkat int // zero value: 0
	var biayaPerPesanSingkat float64    // zero value: 0.0
	var memilikiIzin bool               // zero value: false
	var namaPengguna string             // zero value: "" (string kosong)

	// fmt.Printf memformat output dengan verb: %v (default), %f (desimal), %q (string dengan tanda kutip).
	fmt.Printf("%v %f %v %q\n", batasPengirimanPesanSingkat, biayaPerPesanSingkat, memilikiIzin, namaPengguna)
}
