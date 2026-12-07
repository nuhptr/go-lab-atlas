package main

import (
	"fmt"
)

/**
 * getSMSErrorString membentuk pesan kesalahan pengiriman SMS yang menyertakan
 * biaya dalam format dua desimal dan nomor penerima.
 * Konsep Go: pemformatan string error yang informatif menggunakan fmt.Sprintf.
 */
func getSMSErrorString(cost float64, recipient string) string {
	// Menggunakan verb %.2f untuk memformat angka desimal hingga dua angka di belakang koma.
	return fmt.Sprintf("SMS that costs $%.2f to be sent to '%v' can not be sent",
		cost,
		recipient,
	)
}

/**
 * testSMSErrorString mencetak string error hasil pemformatan beserta garis pemisah.
 * Konsep Go: pemisahan fungsi pembentuk pesan error dari logika pencetakan.
 */
func testSMSErrorString(cost float64, recipient string) {
	formattedErrorMessage := getSMSErrorString(cost, recipient)
	fmt.Println(formattedErrorMessage)
	fmt.Println("====================================")
}

/**
 * runFormattingErrorStringsExercise menjalankan latihan pemformatan string
 * pesan kesalahan dengan berbagai kombinasi biaya dan nomor tujuan.
 */
func runFormattingErrorStringsExercise() {
	testSMSErrorString(1.4, "+1 (435) 555 0923")
	testSMSErrorString(2.1, "+2 (702) 555 3452")
	testSMSErrorString(32.1, "+1 (801) 555 7456")
	testSMSErrorString(14.4, "+1 (234) 555 6545")
}
