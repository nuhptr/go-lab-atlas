package main

import "fmt"

/**
 * runTypesExercise mendemonstrasikan nilai default (zero value) dari tipe data
 * dasar di Go saat variabel dideklarasikan tanpa nilai awal.
 */
func runTypesExercise() {
	// Variabel tanpa inisialisasi otomatis mendapat zero value sesuai tipenya:
	var smsSendingLimit int // zero value: 0
	var costPerSMS float64  // zero value: 0.0
	var hasPermission bool  // zero value: false
	var username string     // zero value: "" (string kosong)

	// fmt.Printf memformat output dengan verb: %v (default), %f (desimal), %q (string dengan tanda kutip).
	fmt.Printf("%v %f %v %q\n", smsSendingLimit, costPerSMS, hasPermission, username)
}
